package main

import (
	"archive/zip"
	"encoding/base64"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

var _ = registerToken()

func registerToken() bool {
	gob.Register(map[string]any{})
	gob.Register(map[string]bool{})
	gob.Register(struct{}{})
	return true
}

type ApiRequest struct {
	Action  string         `json:"action" binding:"required"`
	Version int            `json:"version" binding:"required"`
	Params  map[string]any `json:"params"`
}

func apiHandler(c *gin.Context) {
	var request ApiRequest
	var err error

	if err = c.ShouldBindJSON(&request); err != nil {
		logRequest(c, err)
		jsonError(c, CreateApiError(BadRequestError))
		return
	}

	defer func() {
		if err := recover(); err != nil {
			jsonError(c, CreateApiError(UnexpectedError))
			log.Println(err, string(debug.Stack()))
		}
	}()

	session := initSession(c)

	var apiError apiError
	switch request.Action {
	case "get-items":
		apiError = apiGetItems(c)
	case "get-my-items":
		apiError = apiGetMyItems(c, session)
	case "upload-item":
		apiError = apiUploadItem(c, session, request.Params)
	default:
		apiError = CreateApiError(NotFoundError)
	}

	if err := session.Save(); err != nil {
		logRequest(c, fmt.Errorf("error while saving session: %w", err))
	}

	if apiError != nil {
		jsonError(c, apiError)
	}
}

func initSession(c *gin.Context) sessions.Session {
	session := getSession(c)
	return session
}

func apiGetItems(c *gin.Context) apiError {
	files, err := getItems(itemParams{Sort: itemSort{Ascending: true}})

	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	for i := range files {
		files[i].PreviewUrl = strings.Replace(files[i].PreviewUrl, ugcUrlPrefix, "/", 1)
	}

	jsonSuccess(c, map[string]any{"items": files})
	return nil
}

func apiGetMyItems(c *gin.Context, s sessions.Session) apiError {
	steamId64, ok := s.Get("steam_id_64").(string)
	if !ok {
		return CreateApiError(NotLoggedError)
	}

	items, err := getCreatorItems(440, steamId64)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	uploaded, err := getCreatorUploadedItems(steamId64)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	for i := range items {
		items[i].PreviewUrl = strings.Replace(items[i].PreviewUrl, ugcUrlPrefix, "/", 1)
	}

	jsonSuccess(c, map[string]any{"items": items, "uploaded": uploaded})
	return nil
}

func apiUploadItem(c *gin.Context, s sessions.Session, params map[string]any) apiError {
	var publishedfileid string
	var styleF float64
	var style uint
	var file string
	var filename string
	var title string
	var ok bool

	if publishedfileid, ok = params["publishedfileid"].(string); !ok {
		logRequest(c, errors.New("publishedfileid ko"))
		return CreateApiError(InvalidParams)
	}

	if styleF, ok = params["style"].(float64); !ok {
		logRequest(c, errors.New("style ko"))
		return CreateApiError(InvalidParams)
	}
	style = uint(styleF)

	if file, ok = params["file"].(string); !ok {
		return CreateApiError(InvalidParams)
	}

	if filename, ok = params["filename"].(string); !ok {
		return CreateApiError(InvalidParams)
	}

	if title, ok = params["title"].(string); !ok {
		return CreateApiError(InvalidParams)
	}

	// Sanitize filename
	filename = regexp.MustCompile(`\.zip$`).ReplaceAllString(filename, "")
	filename = regexp.MustCompile(`[^A-Za-z0-9_ ]`).ReplaceAllString(filename, "")
	if filename == "" {
		filename = publishedfileid
	}
	filename += ".zip"

	steamId64, ok := s.Get("steam_id_64").(string)
	if !ok {
		return CreateApiError(NotLoggedError)
	}

	uploaded, err := getItemStyles(steamId64, publishedfileid)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	var maxStyle uint = 0
	for _, i := range uploaded {
		if i.Style > maxStyle {
			maxStyle = i.Style
		}
	}

	if style > maxStyle+1 {
		logRequest(c, errors.New("style > maxStyle + 1"))
		return CreateApiError(InvalidParams)
	}

	// File is in base64, convert it to binary
	b64data := file[strings.IndexByte(file, ',')+1:] // Remove data:application/zip;base64,
	reader := base64.NewDecoder(base64.StdEncoding, strings.NewReader(b64data))

	data, err := io.ReadAll(reader)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	zipDirPath := path.Join(config.UploadPath, steamId64, publishedfileid, strconv.Itoa(int(style)))
	zipPath := path.Join(zipDirPath, filename)
	extractPath := path.Join(config.UgcPath, steamId64, publishedfileid, strconv.Itoa(int(style)))

	err = os.MkdirAll(zipDirPath, 0755)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	err = os.WriteFile(zipPath, data, 0666)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	err = insertItemStyle(steamId64, publishedfileid, style, title)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	err = unzip(zipPath, extractPath)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	jsonSuccess(c, map[string]any{})
	return nil
}

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	os.MkdirAll(dest, 0755)

	// Closure to address file descriptors issue with all the deferred .Close() methods
	extractAndWriteFile := func(f *zip.File) error {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		path := strings.ReplaceAll(f.Name, "\\", "/")
		path = filepath.Join(dest, path)

		// Check for ZipSlip (Directory traversal)
		if !strings.HasPrefix(path, filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("illegal file path: %s", path)
		}

		if f.FileInfo().IsDir() {
			err := os.MkdirAll(path, 0755)
			if err != nil {
				return err
			}
		} else {
			err := os.MkdirAll(filepath.Dir(path), 0755)
			if err != nil {
				return err
			}

			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
			if err != nil {
				return err
			}
			defer f.Close()

			_, err = io.Copy(f, rc)
			if err != nil {
				return err
			}
		}
		return nil
	}

	for _, f := range r.File {
		err := extractAndWriteFile(f)
		if err != nil {
			return err
		}
	}

	return nil
}
