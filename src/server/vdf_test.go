package main_test

import (
	"encoding/json"
	"log"
	"os"
	"testing"

	"github.com/baldurstod/vdf"
	main "workshop.tf/src/server"
)

func TestManifest(t *testing.T) {
	content, err := os.ReadFile("manifest.txt")
	if err != nil {
		t.Error(err)
		return
	}

	vdf := vdf.VDF{}
	root := vdf.Parse(([]byte)(content), nil)

	j, err := main.ManifestToJson(&root)
	if err != nil {
		t.Error(err)
		return
	}

	out, err := json.Marshal(j)
	if err != nil {
		t.Error(err)
		return
	}
	log.Println(string(out))

	os.WriteFile(`./test.json`, out, 0666)
}
