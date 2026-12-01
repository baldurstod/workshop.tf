package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	steamworkshop "github.com/baldurstod/go-steam-workshop"
)

var apiKey = ""
var appId = -1

const retries = 10
const refreshDelay = 10 * time.Minute

const FileDetailsUrl = "https://steamcommunity.com/sharedfiles/filedetails/?id="

var DataMiniProfileRegeExp = regexp.MustCompile(`data-miniprofile=\"(\d*)\"`)

func runWorkshopTasks() {
	updateWorkshopTask()
	updateCoCreatorsTask()
}

func updateWorkshopTask() {
	go func() {
		var err error
		now := time.Now()
		last := time.Now()

		for {
			now = time.Now()
			if now.Sub(last) > time.Hour*24 {
				// Every day, make a full scan
				_, err = refreshItems(true, steamworkshop.K_PublishedFileQueryType_RankedByPublicationDate)
				if err != nil {
					log.Println("an error occured while refreshing items", err)
				}
				last = time.Now()
			} else {
				// Make a partial scan

				// Scan new items
				_, err = refreshItems(false, steamworkshop.K_PublishedFileQueryType_RankedByPublicationDate)
				if err != nil {
					log.Println("an error occured while refreshing items", err)
				}

				// Scan updated items
				_, err := refreshItems(false, steamworkshop.K_PublishedFileQueryType_RankedByLastUpdatedDate)
				if err != nil {
					log.Println("an error occured while refreshing items", err)
				}
			}
			if err != nil {
				log.Println("an error occured while refreshing items", err)
			}
			time.Sleep(refreshDelay)
		}
	}()
}

func updateCoCreatorsTask() {
	go func() {
		for {
			updateCoCreators()
			time.Sleep(time.Minute)
		}
	}()
}

func refreshItems(full bool, queryType steamworkshop.EPublishedFileQueryType) ([]string, error) {
	//return steamworkshop.RefreshPublishedFiles(context.TODO(), db, config.ApiKey, 440, full,
	ctx, _ := context.WithTimeout(context.Background(), 2*time.Second)
	return steamworkshop.RefreshPublishedFiles(ctx, db, config.ApiKey, 440, full,
		steamworkshop.WithQueryType(queryType),
		steamworkshop.WithFileType(steamworkshop.K_PFI_MatchingFileType_Items),
		steamworkshop.WithReturnPreviews(),
		steamworkshop.WithReturnVoteData(),
		steamworkshop.WithReturnTags(),
		steamworkshop.WithReturnMetadata(),
		steamworkshop.WithReturnKvTags(),
	)
}

func updateCoCreators() error {
	for {
		publishedfileid, err := getOutdatedCoCreators()

		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}

		err = UpdateItemCoCreators(publishedfileid)
		if err != nil {
			return err
		}

		// Sleep 30 second to avoid 429 too many requests
		time.Sleep(30 * time.Second)
	}
}

var SteamProfileBase = big.NewInt(76561197960265728)

func UpdateItemCoCreators(publishedfileid string) error {
	// Fetch the workshop item page
	content, err := fetchPage(FileDetailsUrl + publishedfileid)
	if err != nil {
		log.Println("Failed to fetch page for item id " + publishedfileid)
		return nil
	}

	// Discard everything after profileBlock
	index := strings.Index(content, "<div id=\"profileBlock\"")
	if index == -1 {
		log.Println("Failed to parse page for item id " + publishedfileid)
		return nil
	}

	content = content[0:index]

	// Search the creators in the mini profiles
	matches := DataMiniProfileRegeExp.FindAllSubmatch([]byte(content), -1)
	creators := map[string]struct{}{}
	for _, match := range matches {
		s := string(match[1])
		n := new(big.Int)
		n, ok := n.SetString(s, 10)
		if !ok {
			return errors.New("Failed to parse co creator " + s)
		}

		// Convert to the steam id 64
		n = n.Add(n, SteamProfileBase)
		creators[n.String()] = struct{}{}
	}

	// Insert the co creator
	err = insertCoCreators(publishedfileid, creators)
	if err != nil {
		return err
	}

	return nil
}

// Read the content of a single http page
func fetchPage(url string) (string, error) {
	var resp *http.Response
	var err error

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("DNT", "1")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:161.0) Gecko/20100101 Firefox/161.0")

	for range 10 {
		resp, err = new(http.Client).Do(req)
		resp, err = http.Get(url)

		if err != nil {
			return "", err
		}

		if resp.StatusCode != 429 {
			// Exit the loop unless we have a code 429 Too Many Requests
			break
		}

		// Error 429: 2 minute cooldown
		time.Sleep(2 * time.Minute)
	}

	content, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// Insert co creators
func insertCoCreators(publishedfileid string, creators map[string]struct{}) error {
	if db == nil {
		return errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	_, err := db.Exec(`DELETE FROM cocreators WHERE publishedfileid = $1;`,
		publishedfileid,
	)
	if err != nil {
		return fmt.Errorf("failed to insert cocreator "+publishedfileid+" : <%w>", err)
	}

	for creator := range creators {
		_, err := db.Exec(`INSERT INTO cocreators (publishedfileid, creator, time_updated) VALUES ($1, $2, (SELECT time_updated FROM published_files WHERE publishedfileid = $1));`,
			publishedfileid,
			creator,
		)

		if err != nil {
			return fmt.Errorf("failed to insert cocreator "+publishedfileid+" "+creator+" : <%w>", err)
		}
	}

	return nil
}
