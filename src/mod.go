package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Mod struct {
	Name 			string `json:"name"`
	VersionNumber 	string `json:"version_number"`
	Changelog 		string `json:"changelog"`
	Dependencies 	[]ModDependency `json:"dependencies"`
	GameVersions 	[]string `json:"game_versions"`
	VersionType 	string `json:"version_type"`
	Loaders 		[]string `json:"loaders"`
	Featured 		bool `json:"featured"`
	Status 			string `json:"status"`
	RequestedStatus string `json:"requested_status"`
	Id 				string `json:"id"`
	ProjectId 		string `json:"project_id"`
	AuthorId 		string `json:"author_id"`
	DatePublished 	time.Time `json:"date_published"`
	Downloads 		int64 `json:"downloads"`
	ChangelogUrl 	string `json:"changelog_url"`
	Files 			[]ModFile `json:"files"`
}

type ModDependency struct {
	VersionId 		string `json:"version_id"`
	ProjectId 		string `json:"project_id"`
	Filename  		string `json:"file_name"`
	DependencyType 	string `json:"dependency_type"`
}

type ModFile struct {
	Hashes 		map[string]string `json:"hashes"`
	Url 		string `json:"url"`
	Filename 	string `json:"filename"`
	Primary 	bool `json:"primary"`
	Size 		int64 `json:"size"`
	FileType 	string `json:"file_type"`
}


func getMod(hash string) (Mod, bool) {
	resp, err := http.Get("https://api.modrinth.com/v2/version_file/" + hash + "?algorithm=sha512")
	if err != nil {
	    return Mod{}, false
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		return Mod{}, false
	}
	
	var mod Mod
	err = json.NewDecoder(resp.Body).Decode(&mod)
	if err != nil {
	    fmt.Printf("Error while decoding response in json, to %T\n", mod)
	}

	return mod, true
}

func (m Mod) print() {
	fmt.Print(m.Name + " ")
	fmt.Print("(" + m.VersionType + ")\n")
	fmt.Println(m.GameVersions)
	fmt.Println(m.Loaders)
	fmt.Printf("%v from %v\n", m.Downloads, m.DatePublished.Format("2006/01/02 15:04"))

	for i := range m.Files {
		fmt.Printf("- %v with size %vb\n", m.Files[i].Hashes["sha512"], m.Files[i].Size)
	}
}