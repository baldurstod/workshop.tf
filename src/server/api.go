package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/baldurstod/vdf"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

var _ = registerToken()

const MAX_WRITTEN_DATAS = 50000000
const MAX_WRITTEN_FILES = 200
const MANIFEST = "manifest.txt"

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
	case "delete-style":
		apiError = apiDeleteStyle(c, session, request.Params)
	// Leave upload-item2 disabled unless the server is offline: no check is done
	//case "upload-item2":
	//	apiError = apiUploadItem2(c, request.Params)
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

	for _, file := range files {
		file.PreviewUrl = strings.Replace(file.PreviewUrl, ugcUrlPrefix, "/", 1)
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

	err = insertItemStyle(publishedfileid, style, title, time.Now())
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	err = unzip(zipPath, extractPath, steamId64, publishedfileid)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	jsonSuccess(c, map[string]any{})
	return nil
}

func apiDeleteStyle(c *gin.Context, s sessions.Session, params map[string]any) apiError {
	var publishedfileid string
	var styleF float64
	var style uint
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

	steamId64, ok := s.Get("steam_id_64").(string)
	if !ok {
		return CreateApiError(NotLoggedError)
	}

	// Check if the item exists for this creator / id / style
	_, err := getItemStyle(steamId64, publishedfileid, style)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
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

	if style != maxStyle {
		logRequest(c, errors.New("deleted style should be the last style"))
		return CreateApiError(InvalidParams)
	}

	err = deleteItemStyle(publishedfileid, style)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	jsonSuccess(c, map[string]any{})
	return nil
}

func apiUploadItem2(c *gin.Context, params map[string]any) apiError {
	var publishedfileid string
	var steamId64 string
	var styleF float64
	var style uint
	var file string
	var filename string
	var timeUploaded float64
	var ok bool

	if publishedfileid, ok = params["publishedfileid"].(string); !ok {
		logRequest(c, errors.New("publishedfileid ko"))
		return CreateApiError(InvalidParams)
	}

	if steamId64, ok = params["creator"].(string); !ok {
		logRequest(c, errors.New("creator ko"))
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

	if timeUploaded, ok = params["time_uploaded"].(float64); !ok {
		return CreateApiError(InvalidParams)
	}

	// Sanitize filename
	filename = regexp.MustCompile(`\.zip$`).ReplaceAllString(filename, "")
	filename = regexp.MustCompile(`[^A-Za-z0-9_ ]`).ReplaceAllString(filename, "")
	if filename == "" {
		filename = publishedfileid
	}
	filename += ".zip"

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

	err = insertItemStyle(publishedfileid, style, "", time.Unix(int64(timeUploaded), 0))
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	err = unzip(zipPath, extractPath, steamId64, publishedfileid)
	if err != nil {
		logRequest(c, err)
		return CreateApiError(UnexpectedError)
	}

	jsonSuccess(c, map[string]any{})
	return nil
}

func unzip(src string, dest string, steamId64 string, publishedfileid string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	os.MkdirAll(dest, 0755)

	return unzip2(&r.Reader, dest, steamId64, publishedfileid, 0)
}

func unzip2(r *zip.Reader, dest string, steamId64 string, publishedfileid string, depth int) error {
	if depth > 1 {
		return fmt.Errorf("only one zip nesting is allowed")
	}
	var totalWrittenBytes int64 = 0
	var totalWrittenFiles int = 0

	for _, f := range r.File {
		if f.Name == MANIFEST {
			// Process the manifest
			err := writeManifest(dest, f, publishedfileid)
			if err != nil {
				return err
			}
		} else {
			// Extract the game files
			switch filepath.Ext(f.Name) {
			case ".vmt", ".vtf", ".mdl", ".vvd", ".vtx":
				written, err := extractAndWriteFile(dest, f, steamId64, publishedfileid)
				if err != nil {
					return err
				}
				totalWrittenBytes += written
				totalWrittenFiles++
				if totalWrittenBytes > MAX_WRITTEN_DATAS {
					return fmt.Errorf("too much data written %d", totalWrittenBytes)
				}
				if totalWrittenFiles > MAX_WRITTEN_FILES {
					return fmt.Errorf("too much files written %d", totalWrittenFiles)
				}
			case ".zip":
				rc, err := f.Open()
				if err != nil {
					return err
				}
				defer rc.Close()

				buf, err := io.ReadAll(rc)
				if err != nil {
					return err
				}
				reader := bytes.NewReader(buf)
				r, err := zip.NewReader(reader, int64(len(buf)))
				if err != nil {
					return err
				}
				return unzip2(r, dest, steamId64, publishedfileid, depth+1)
			}
		}
	}

	return nil
}

func extractAndWriteFile(dest string, f *zip.File, steamId64 string, publishedfileid string) (written int64, err error) {
	rc, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()

	path := strings.ReplaceAll(f.Name, "\\", "/")
	path = filepath.Join(dest, path)

	// Check for ZipSlip (Directory traversal)
	if !strings.HasPrefix(path, filepath.Clean(dest)+string(os.PathSeparator)) {
		return 0, fmt.Errorf("illegal file path: %s", path)
	}

	if f.FileInfo().IsDir() {
		err := os.MkdirAll(path, 0755)
		if err != nil {
			return 0, err
		}
		return 0, nil
	} else {
		err := os.MkdirAll(filepath.Dir(path), 0755)
		if err != nil {
			return 0, err
		}

		outputFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
		if err != nil {
			return 0, err
		}
		defer outputFile.Close()

		written, err := io.Copy(outputFile, rc)
		if err != nil {
			return 0, err
		}

		switch filepath.Ext(f.Name) {
		case ".mdl", ".vvd":
			// Covert user id and item id
			outPath := path + "_out"
			cmd := exec.Command("./rs-source1-covert", "--input", path, "--output", outPath, "--user", steamId64, "--item", publishedfileid)

			stdout, _ := cmd.StdoutPipe()
			stderr, _ := cmd.StderrPipe()

			if err := cmd.Start(); err != nil {
				fmt.Println(err)
				break
			}
			stdOut, _ := io.ReadAll(stdout)
			stdErr, _ := io.ReadAll(stderr)

			err = cmd.Wait()
			if err != nil {
				fmt.Println(string(stdOut), string(stdErr))
				log.Printf("Error while coverting file %s %s %s %s\n", f.Name, err, string(stdOut), string(stdErr))
			} else {
				err := os.Rename(outPath, path)
				if err != nil {
					log.Printf("Error while coverting file %s \n", err)
				}
			}
		}

		return written, nil
	}
}

func writeManifest(dest string, f *zip.File, publishedfileid string) (err error) {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	buf, err := io.ReadAll(rc)
	if err != nil {
		return err
	}

	vdf := vdf.VDF{}
	root := vdf.Parse(([]byte)(buf), nil)

	j, err := ManifestToJson(&root)
	if err != nil {
		return err
	}

	out, err := json.Marshal(j)
	if err != nil {
		return err
	}

	os.WriteFile(filepath.Join(dest, publishedfileid+".json"), out, 0666)

	return nil
}

func ManifestToJson(root *vdf.KeyValue) (map[string]any, error) {
	itemSchema, err := root.GetSubElement([]string{"asset", "ImportSession", "ItemSchema"})
	if err != nil {
		return nil, err
	}

	// Name
	name, err := itemSchema.GetString("import_name")
	if err != nil {
		return nil, err
	}

	// Use by classes
	usedByClasses := []string{}
	used, err := itemSchema.GetStringMap("used_by_classes")
	if err == nil {
		for key, value := range *used {
			if value == "1" {
				usedByClasses = append(usedByClasses, key)

			}
		}
	}

	// capabilities
	paintable := false
	if kv, err := itemSchema.GetSubElement([]string{"capabilities", "paintable"}); err == nil {
		if s, err := kv.ToString(); err == nil {
			if s == "1" {
				paintable = true
			}
		}
	}

	// model player
	modelPlayer, err := itemSchema.GetString("model_player")

	// model player per class
	modelPlayerPerClass := map[string]string{}
	models, err := itemSchema.GetStringMap("model_player_per_class")
	if err == nil {
		for key, value := range *models {
			modelPlayerPerClass[key] = value
		}
	}

	// Use by classes
	playerBodygroups := map[string]string{}
	bodygroups, err := itemSchema.GetSubElementStringMap([]string{"visuals", "player_bodygroups"})
	if err == nil {
		for key, value := range *bodygroups {
			if value == "1" {
				//playerBodygroups = append(playerBodygroups, key)
				playerBodygroups[key] = "1"
			}
		}
	}

	// prefabs
	prefab, err := itemSchema.GetString("prefab")
	if err == nil {
		for _, prefab := range strings.Split(prefab, " ") {
			switch prefab {
			case "hat":
				playerBodygroups["hat"] = "1"
			case "score_reward_hat":
				playerBodygroups["hat"] = "1"
				playerBodygroups["headphones"] = "1"
			case "backpack":
				playerBodygroups["backpack"] = "1"
				playerBodygroups["medic_backpack"] = "1"
			case "grenades":
				playerBodygroups["grenades"] = "1"
			}
		}
	}

	return map[string]any{
		"result": 1,
		"item": map[string]any{
			"name":                   name,
			"used_by_classes":        usedByClasses,
			"paintable":              paintable,
			"model_player":           modelPlayer,
			"model_player_per_class": modelPlayerPerClass,
			"player_bodygroups":      playerBodygroups,
		},
	}, nil
}
