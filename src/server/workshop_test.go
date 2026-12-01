package main_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	main "workshop.tf/src/server"
)

var config = main.Config{}

func init() {
	content, err := os.ReadFile("../../config.json")
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}
	err = json.Unmarshal(content, &config)
	if err != nil {
		log.Fatalf("Failed to Unmarshal config: %v", err)
	}
}

/*
func TestCoCreator(t *testing.T) {
	main.InitItemsDB(config.Steam.DB)
	//db := openPostgre(config.Steam.DB.Datasource)
	defer closePostgre()
	id := "3847500585"
	err := main.UpdateItemCoCreators(id)
	if err != nil {
		t.Error(err)
		return
	}
}
*/

func TestUpload(t *testing.T) {
	db := openPostgre(config.Steam.DB.Datasource)
	defer closePostgre()

	root := "/nfs/backup/backup_server/workshop.tf/home/workshoptf/upload"
	failed := map[string]struct{}{}

	count := 0
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}
		if !d.IsDir() {
			publishedfileid := filepath.Base(filepath.Dir(path))
			fmt.Println(d.Name(), publishedfileid)
			count++

			fileInfo, err := d.Info()
			if err != nil {
				log.Fatal(err)
			}

			err = insertItem(db, publishedfileid, fileInfo.ModTime())
			if err != nil {
				//log.Fatal(err)
				failed[publishedfileid] = struct{}{}
			}

		}
		return nil
	})
	fmt.Println(count)
	//fmt.Println(failed)

	j, _ := json.MarshalIndent(&failed, "", "\t")

	os.WriteFile("../../failed.json", j, 0666)
	/*
		if err != nil {
			logRequest(c, err)
			return CreateApiError(UnexpectedError)
		}
	*/

	/*
		if err != nil {
			t.Error(err)
			return
		}
	*/
}

func insertItem(db *sql.DB, publishedfileid string, uploaded time.Time) error {
	if db == nil {
		return errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	var err error

	title, err := getItemTitle(db, publishedfileid)
	if err != nil {
		return fmt.Errorf("failed to call getItemTitle: <%w>", err)
	}

	_, err = db.Exec(`INSERT INTO uploaded_files (publishedfileid, style, title, time_uploaded, time_updated, disabled)
	VALUES ($1, $2, $3, $4, $5, false)`,
		publishedfileid,
		0,
		title,
		uploaded,
		uploaded,
	)

	if err != nil {
		return fmt.Errorf("failed to insert style : <%w>", err)
	}

	return nil
}

func getItemTitle(db *sql.DB, publishedfileid string) (string, error) {
	if db == nil {
		return "", errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `SELECT title FROM published_files WHERE publishedfileid = $1;`
	row := db.QueryRow(query, publishedfileid)

	var title string

	err := row.Scan(&title)
	if err != nil {
		return "", fmt.Errorf("failed to scan row in FindMockupStyles: <%w>", err)
	}

	return title, nil
}

var dbs = []*sql.DB{}

func openPostgre(dataSourceName string) *sql.DB {
	var err error
	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		log.Fatal(err)
	}

	// db.Open() only creates a connection pool, and doesn't actually establish
	// a connection. To ensure the connection works you need to do *something*
	// with a connection.
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	dbs = append(dbs, db)

	return db
}

func closePostgre() {
	for _, db := range dbs {
		if db != nil {
			db.Close()
		}
	}
}
