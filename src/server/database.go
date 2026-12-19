package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	workshop "github.com/baldurstod/go-steam-workshop"
	"github.com/go-viper/mapstructure/v2"
	_ "github.com/lib/pq"
)

var db *sql.DB

func initItemsDB(config Database) {
	db = openPostgre(config.Datasource)
}

var sortFields = map[string]string{
	"index":         "publishedfileid",
	"name":          "title",
	"subscriptions": "subscriptions",
	"updated":       "time_updated",
	"created":       "time_created",
}

// Insert an item in database
// Return true if the item was inserted or updated, false if it was up to date or an error occured
func insertItem(item map[string]any) (bool, error) {
	if db == nil {
		return false, errors.New("database is not initialized. Did you forgot to call openPostgre ?")
	}

	var workshopItem WorkshopItem
	err := mapstructure.Decode(item, &workshopItem)
	if err != nil {
		return false, fmt.Errorf("an error occured while decoding workshop item : <%w>", err)
	}

	var tags = []string{}

	for _, t := range workshopItem.Tags {
		tags = append(tags, t.Tag)
	}

	j, err := json.Marshal(&item)
	if err != nil {
		return false, fmt.Errorf("failed to marshal item: <%w>", err)
	}

	fileId, err := strconv.ParseUint(workshopItem.Publishedfileid, 10, 64)
	if err != nil {
		return false, fmt.Errorf("failed to convert Publishedfileid "+workshopItem.Publishedfileid+": <%w>", err)
	}

	fileSize, err := strconv.ParseUint(workshopItem.FileSize, 10, 64)
	if err != nil {
		return false, fmt.Errorf("failed to convert file size "+workshopItem.FileSize+": <%w> for item "+workshopItem.Publishedfileid, err)
	}

	row := db.QueryRow(`SELECT time_updated from items where publishedfileid = $1;`, fileId)

	var timeUpdated time.Time

	err = row.Scan(&timeUpdated)
	if err != nil && err != sql.ErrNoRows {
		return false, fmt.Errorf("failed to scan row in insertItem: <%w>", err)
	}

	if err != sql.ErrNoRows && timeUpdated == workshopItem.TimeUpdated {
		return false, nil
	}

	_, err = db.Exec(`INSERT INTO items (
	publishedfileid, title, time_created, time_updated, creator, tags, file_size, file_url, preview_url, subscriptions, consumer_appid, maybe_inappropriate_sex, maybe_inappropriate_violence, detail )
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14 )
	ON CONFLICT (publishedfileid) DO UPDATE SET
	title = $2,
	time_created = $3,
	time_updated = $4,
	creator = $5,
	tags = $6,
	file_size = $7,
	file_url = $8,
	preview_url = $9,
	subscriptions = $10,
	consumer_appid = $11,
	maybe_inappropriate_sex = $12,
	maybe_inappropriate_violence = $13,
	detail = $14
	`,
		fileId,
		workshopItem.Title,
		workshopItem.TimeCreated,
		workshopItem.TimeUpdated,
		workshopItem.Creator,
		tags,
		fileSize,
		workshopItem.FileUrl,
		workshopItem.PreviewUrl,
		workshopItem.Subscriptions,
		workshopItem.ConsumerAppid,
		workshopItem.MaybeInappropriateSex,
		workshopItem.MaybeInappropriateViolence,
		j,
	)

	if err != nil {
		return false, fmt.Errorf("failed to insert workshop item "+workshopItem.Publishedfileid+" : <%w>", err)
	}

	return true, nil
}

type itemFilter struct {
	Name string   `json:"name" mapstructure:"name"`
	Tags []string `json:"tags" mapstructure:"tags"`
}

type itemSort struct {
	Field     string `json:"field" mapstructure:"field"`
	Ascending bool   `json:"ascending" mapstructure:"ascending"`
}

type itemParams struct {
	Filter itemFilter `json:"filter" mapstructure:"filter"`
	Sort   itemSort   `json:"sort" mapstructure:"sort"`
}

func getItems(params itemParams) ([]WorkshopItemSummary, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	sortField, found := sortFields[params.Sort.Field]
	if !found {
		sortField = "time_created"
	}

	var sortDirection = "desc"
	if params.Sort.Ascending {
		sortDirection = "asc"
	}

	query := `SELECT published_files.publishedfileid, creator, style, uploaded_files.title, preview_url, time_created, published_files.time_updated, subscriptions, array_to_json(tags)
	FROM published_files INNER JOIN uploaded_files ON published_files.publishedfileid = uploaded_files.publishedfileid
	WHERE published_files.disabled = false AND uploaded_files.disabled = false ORDER BY ` + sortField + ` ` + sortDirection + ` LIMIT(50000);`
	res, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query "+query+"in getItems: <%w>", err)
	}
	defer res.Close()

	result := []WorkshopItemSummary{}

	for res.Next() {
		var publishedfileid string
		var creator string
		var style uint
		var title string
		var fileUrl string
		var timeCreated time.Time
		var timeUpdated time.Time
		var subscriptions uint64
		var tags string

		err = res.Scan(&publishedfileid, &creator, &style, &title, &fileUrl, &timeCreated, &timeUpdated, &subscriptions, &tags)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row in getItems: <%w>", err)
		}
		var arr []string
		err = json.Unmarshal([]byte(tags), &arr)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: <%w>", err)
		}

		result = append(result, WorkshopItemSummary{publishedfileid, creator, style, title, fileUrl, timeCreated, timeUpdated, subscriptions, arr})
	}

	// Check if we have an error
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("failed to get next row in getItems: <%w>", err)
	}

	return result, nil
}

func getCreatorItems(appId uint, creator string) ([]WorkshopItemSummary, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	files, err := getPublishedFiles(db, appId, workshop.FileParams{Filter: workshop.FileFilter{Creator: creator, Types: []string{"Model"}}})

	items := []WorkshopItemSummary{}
	for _, file := range files {
		items = append(items, WorkshopItemSummary{file.Publishedfileid, file.Creator, 0, file.Title, file.PreviewUrl, file.TimeCreated, file.TimeUpdated, file.Subscriptions, file.Tags})
	}

	return items, err
}

func getPublishedFiles(db *sql.DB, appId uint, params workshop.FileParams) ([]workshop.WorkshopFileSummary, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	sortField, found := sortFields[params.Sort.Field]
	if !found {
		sortField = "time_created"
	}

	var sortDirection = "desc"
	if params.Sort.Ascending {
		sortDirection = "asc"
	}

	valueIndex := 2

	values := []any{appId}
	creatorPredicate := ""
	if params.Filter.Name != "" {
		creatorPredicate = " AND title ILIKE $" + strconv.Itoa(valueIndex)
		valueIndex++
		values = append(values, "%"+strings.ReplaceAll(strings.ReplaceAll(params.Filter.Name, "%", `\%`), "_", `\_`)+"%")
	}

	if params.Filter.Creator != "" {
		creatorPredicate = " AND (published_files.creator = $" + strconv.Itoa(valueIndex) + " OR cocreators.creator = $" + strconv.Itoa(valueIndex) + " )"
		valueIndex++
		values = append(values, params.Filter.Creator)
	}

	keys := []string{}
	for _, v := range params.Filter.Tags {
		keys = append(keys, " AND $"+strconv.Itoa(valueIndex)+"=ANY(tags)")
		values = append(values, v)
		valueIndex++
	}

	tagsPredicate := strings.Join(keys, "")

	types := []string{}
	typesPredicate := ""
	if len(params.Filter.Types) > 0 {
		for _, v := range params.Filter.Types {
			types = append(types, " OR $"+strconv.Itoa(valueIndex)+"=ANY(tags)")
			values = append(values, v)
			valueIndex++
		}
		typesPredicate = " AND ( TRUE " + strings.Join(types, "") + ") "
	}

	query := `SELECT published_files.publishedfileid, published_files.creator, title, preview_url, published_files.time_created, published_files.time_updated, subscriptions, array_to_json(tags)
	FROM published_files LEFT JOIN cocreators ON published_files.publishedfileid = cocreators.publishedfileid
	WHERE disabled = false AND consumer_appid = $1` + creatorPredicate + tagsPredicate + typesPredicate + ` ORDER BY ` + sortField + ` ` + sortDirection + ` LIMIT(50000);` // TODO: set limit as a param

	res, err := db.Query(query, values...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query "+query+"in getPublishedFiles: <%w>", err)
	}
	defer res.Close()

	result := []workshop.WorkshopFileSummary{}

	for res.Next() {
		var publishedfileid string
		var creator string
		var title string
		var fileUrl string
		var timeCreated time.Time
		var timeUpdated time.Time
		var subscriptions uint64
		var tags string

		err = res.Scan(&publishedfileid, &creator, &title, &fileUrl, &timeCreated, &timeUpdated, &subscriptions, &tags)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row in getPublishedFiles: <%w>", err)
		}
		var arr []string
		err = json.Unmarshal([]byte(tags), &arr)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: <%w>", err)
		}

		result = append(result, workshop.WorkshopFileSummary{publishedfileid, creator, title, fileUrl, timeCreated, timeUpdated, subscriptions, arr})
	}

	// Check if we have an error
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("failed to get next row in getPublishedFiles: <%w>", err)
	}

	return result, nil
}

func getCreatorUploadedItems(creator string) ([]UploadedItem, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `SELECT published_files.publishedfileid, style, uploaded_files.title
	FROM published_files INNER JOIN uploaded_files ON published_files.publishedfileid = uploaded_files.publishedfileid
	WHERE uploaded_files.disabled = false AND creator = $1;`
	res, err := db.Query(query, creator)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query "+query+"in getCreatorUploadedItems: <%w>", err)
	}
	defer res.Close()

	result := []UploadedItem{}

	for res.Next() {
		var publishedfileid string
		var style uint
		var title string

		err = res.Scan(&publishedfileid, &style, &title)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row in getCreatorUploadedItems: <%w>", err)
		}

		result = append(result, UploadedItem{publishedfileid, style, title})
	}

	// Check if we have an error
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("failed to get next row in getCreatorUploadedItems: <%w>", err)
	}

	return result, nil
}

func getItemStyles(creator string, publishedfileid string) ([]UploadedItem, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `SELECT published_files.publishedfileid, style, uploaded_files.title
	FROM published_files INNER JOIN uploaded_files ON published_files.publishedfileid = uploaded_files.publishedfileid
	WHERE published_files.disabled = false AND creator = $1 AND published_files.publishedfileid = $2;`
	res, err := db.Query(query, creator, publishedfileid)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query "+query+"in getItemStyles: <%w>", err)
	}
	defer res.Close()

	result := []UploadedItem{}

	for res.Next() {
		var publishedfileid string
		var style uint
		var title string

		err = res.Scan(&publishedfileid, &style, &title)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row in getItemStyles: <%w>", err)
		}

		result = append(result, UploadedItem{publishedfileid, style, title})
	}

	// Check if we have an error
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("failed to get next row in getItemStyles: <%w>", err)
	}

	return result, nil
}

func getItemStyle(creator string, publishedfileid string, style uint) (*UploadedItem, error) {
	if db == nil {
		return nil, errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `SELECT uploaded_files.title
	FROM published_files INNER JOIN uploaded_files ON published_files.publishedfileid = uploaded_files.publishedfileid
	WHERE published_files.disabled = false AND creator = $1 AND published_files.publishedfileid = $2 AND uploaded_files.style = $3;`
	row := db.QueryRow(query, creator, publishedfileid, style)

	var title string

	err := row.Scan(&title)
	if err != nil {
		return nil, fmt.Errorf("failed to scan row in getItemStyle: <%w>", err)
	}

	return &UploadedItem{publishedfileid, style, title}, nil
}

func getItemTitle(publishedfileid string) (string, error) {
	if db == nil {
		return "", errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `SELECT title FROM published_files WHERE publishedfileid = $1;`
	row := db.QueryRow(query, publishedfileid)

	var title string

	err := row.Scan(&title)
	if err != nil {
		return "", fmt.Errorf("failed to scan row in getItemTitle: <%w>", err)
	}

	return title, nil
}

func insertItemStyle(publishedfileid string, style uint, title string, uploaded time.Time) error {
	if db == nil {
		return errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	var err error

	if style == 0 {
		title, err = getItemTitle(publishedfileid)
		if err != nil {
			return fmt.Errorf("failed to call getItemTitle: <%w>", err)
		}
	}

	_, err = db.Exec(`INSERT INTO uploaded_files (publishedfileid, style, title, time_uploaded, time_updated, disabled)
	VALUES ($1, $2, $3, $4, $5, false)
	ON CONFLICT (publishedfileid, style) DO UPDATE SET
	style = $2,
	title = $3,
	time_updated = $5,
	disabled = false`,
		publishedfileid,
		style,
		title,
		uploaded,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to insert style : <%w>", err)
	}

	return nil
}

func deleteItemStyle(publishedfileid string, style uint) error {
	if db == nil {
		return errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	var err error

	_, err = db.Exec(`DELETE FROM uploaded_files WHERE publishedfileid = $1 AND style = $2`,
		publishedfileid,
		style,
	)

	if err != nil {
		return fmt.Errorf("failed to delete style : <%w>", err)
	}

	return nil
}

func getOutdatedCoCreators() (string, string, error) {
	if db == nil {
		return "", "", errors.New("database is not initialized. Did you forgot to init postgre ?")
	}

	query := `
	SELECT published_files.publishedfileid, published_files.creator
	FROM published_files LEFT JOIN cocreators
	ON published_files.publishedfileid = cocreators.publishedfileid
	WHERE published_files.time_updated > cocreators.time_updated OR cocreators.time_updated IS NULL
	AND (
		'Sniper' = ANY(tags)
		OR 'Pyro' = ANY(tags)
		OR 'Spy' = ANY(tags)
		OR 'Scout' = ANY(tags)
		OR 'Soldier' = ANY(tags)
		OR 'Demoman' = ANY(tags)
		OR 'Engineer' = ANY(tags)
		OR 'Medic' = ANY(tags)
		OR 'Heavy' = ANY(tags)
	) AND 'Certified Compatible' = ANY(tags)
	ORDER BY published_files.time_updated DESC
	LIMIT(1)
	;
	`
	row := db.QueryRow(query)

	var publishedfileid string
	var creator string

	err := row.Scan(&publishedfileid, &creator)
	if err != nil {
		return "", "", fmt.Errorf("failed to scan row in getOutdatedCoCreators: <%w>", err)
	}

	return publishedfileid, creator, nil
}
