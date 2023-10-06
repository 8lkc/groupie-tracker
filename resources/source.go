package resources

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"text/template"
	"time"
)

type Artists struct {
	Id           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	Dates        string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type Data struct {
	Id           int
	Image        string
	Name         string
	Members      []string
	CreationDate int
	FirstAlbum   string
	Locations    []string
	Dates        []string
	Relations    map[string][]string
}

type Dates struct {
	Data []string `json:"dates"`
}

type Locations struct {
	Data []string `json:"locations"`
}

type Relations struct {
	Data map[string][]string `json:"datesLocations"`
}

var Database []Artists
var counter int

func chargerArtist() {

	url := "https://groupietrackers.herokuapp.com/api/artists"

	spaceClient := http.Client{
		Timeout: time.Second * 2, // Timeout after 2 seconds
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		Database = nil
		return
	}

	res, getErr := spaceClient.Do(req)
	if getErr != nil {
		Database = nil
		return
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		Database = nil
		return
	}

	jsonErr := json.Unmarshal(body, &Database)
	if jsonErr != nil {
		Database = nil
		return
	}
}

// func chargerDonnees() {

// 	lesArtists := chargerArtist()
// 	if lesArtists == nil {
// 		Database = nil
// 		return
// 	}

// 	var temp Data
// 	var tempRel map[string][]string

// 	for _, artist := range lesArtists {
// 		temp.Id = artist.Id
// 		temp.Image = artist.Image
// 		temp.Name = artist.Name
// 		temp.Members = artist.Members
// 		temp.CreationDate = artist.CreationDate
// 		temp.FirstAlbum = artist.FirstAlbum
// 		temp.Locations = chargerLocations(artist.Locations)
// 		for i := range temp.Locations {
// 			temp.Locations[i] = strings.ReplaceAll(temp.Locations[i], "_", " ")
// 		}
// 		temp.Dates = chargerDates(artist.Dates)
// 		for i := range temp.Dates {
// 			temp.Dates[i] = strings.ReplaceAll(temp.Dates[i], "*", "")
// 		}
// 		tempRel = chargerRelations(artist.Relations)
// 		temp.Relations = make(map[string][]string)
// 		// Replace underscores with spaces in the key
// 		for key, values := range tempRel {
// 			newKey := strings.ReplaceAll(key, "_", " ")
// 			temp.Relations[newKey] = values
// 		}

// 		if temp.Locations == nil || temp.Dates == nil || temp.Relations == nil {
// 			Database = nil
// 			return
// 		}

// 		Database = append(Database, temp)
// 	}
// }

func ChargerDonnees(artist Artists) Data {

	var result Data
	var tempRel map[string][]string

	result.Id = artist.Id
	result.Image = artist.Image
	result.Name = artist.Name
	result.Members = artist.Members
	result.CreationDate = artist.CreationDate
	result.FirstAlbum = artist.FirstAlbum
	result.Locations = chargerLocations(artist.Locations)
	for i := range result.Locations {
		result.Locations[i] = strings.ReplaceAll(result.Locations[i], "_", " ")
		result.Locations[i] = strings.ReplaceAll(result.Locations[i], "-", " - ")
	}
	result.Dates = chargerDates(artist.Dates)
	for i := range result.Dates {
		result.Dates[i] = strings.ReplaceAll(result.Dates[i], "*", "")
	}
	tempRel = chargerRelations(artist.Relations)
	result.Relations = make(map[string][]string)
	// Replace underscores with spaces in the key
	for key, values := range tempRel {
		newKey := strings.ReplaceAll(key, "_", " ")
		newKey = strings.ReplaceAll(newKey, "-", " - ")
		result.Relations[newKey] = values
	}

	return result
}

func chargerDates(url string) []string {

	var dates Dates

	spaceClient := http.Client{
		Timeout: time.Second * 2, // Timeout after 2 seconds
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}

	res, getErr := spaceClient.Do(req)
	if getErr != nil {
		return nil
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		return nil
	}

	jsonErr := json.Unmarshal(body, &dates)
	if jsonErr != nil {
		return nil
	}

	return dates.Data
}

func chargerLocations(url string) []string {

	var locations Locations

	spaceClient := http.Client{
		Timeout: time.Second * 2, // Timeout after 2 seconds
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}

	res, getErr := spaceClient.Do(req)
	if getErr != nil {
		return nil
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		return nil
	}

	jsonErr := json.Unmarshal(body, &locations)
	if jsonErr != nil {
		return nil
	}

	return locations.Data
}

func chargerRelations(url string) map[string][]string {

	var relations Relations

	spaceClient := http.Client{
		Timeout: time.Second * 2, // Timeout after 2 seconds
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil
	}

	res, getErr := spaceClient.Do(req)
	if getErr != nil {
		return nil
	}

	if res.Body != nil {
		defer res.Body.Close()
	}

	body, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		return nil
	}

	jsonErr := json.Unmarshal(body, &relations)
	if jsonErr != nil {
		return nil
	}

	return relations.Data
}

/****************************************************/
/*         (ℹ):=> handle the 'details page'         */
/****************************************************/
//⏬
func Details(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/details" {
		RenderPage("error", "404", w, nil)
	} else {
		id := r.URL.Query().Get("id")
		index, _ := strconv.Atoi(id)
		if index < 1 || index > 52 {
			RenderPage("error", "404", w, nil)
			return
		}
		index--
		if Database == nil {
			RenderPage("error", "500", w, nil)
			return
		}
		Data := ChargerDonnees(Database[index])
		if Data.Locations == nil || Data.Dates == nil || Data.Relations == nil {
			RenderPage("error", "500", w, nil)
			return
		}
		RenderPage("groupie", "details", w, Data)
	}
}

/*************************************************/
/*         (ℹ):=> handle the 'home page'         */
/*************************************************/
//⏬
func Home(w http.ResponseWriter, r *http.Request) {
	if counter == 0 {
		chargerArtist()
		counter++
	}
	if Database == nil {
		RenderPage("error", "500", w, nil)
	} else {
		if r.URL.Path != "/" {
			RenderPage("error", "404", w, nil)
		} else {
			RenderPage("groupie", "index", w, Database)
		}
	}
}

/*************************************************************************************/
/*         (ℹ):=> renders a web page using a template file and provided data         */
/*************************************************************************************/
//⏬
func RenderPage(base, page string, w http.ResponseWriter, data interface{}) {

	shape, errorChecker := template.ParseFiles("./app/pages/bases/"+base+".html", "./app/pages/contents/"+page+".html")

	switch errorChecker {
	case nil:
		shape.Execute(w, data)

	default:
		log.Println("\033[1;31m" + errorChecker.Error() + "\033[0m")
	}
}
