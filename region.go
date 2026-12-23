package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Ville | Город
type GeoCity struct {
	Name       string  `json:"name"`
	Latitude   float64 `json:"lat"`
	Longitude  float64 `json:"lon"`
	Population int     `json:"population"`
}

// Réponse API géographique | Ответ API городов
type CitiesResponse struct {
	Settlements []GeoCity `json:"settlements"`
}

// Carte de ville | Карточка города
type CityCard struct {
	GeoCity
	WeatherImage string // Image météo | Иконка
	WeatherVideo string // Vidéo météo | Видео
	Temperature  string // Température | Температура
}

// Données de la page | Данные страницы
type RegionPage struct {
	Country       string
	RegionID      int
	Cities        []CityCard
	Total         int
	Search        string
	MinPopulation int
	Page          int
	TotalPages    int
	PerPage       int
	HasPrevious   bool
	HasNext       bool
	PreviousURL   string
	NextURL       string
}

// Température reçue d'Open-Meteo | Температура из Open-Meteo
type RegionWeatherResponse struct {
	Current struct {
		Temperature2m *float64 `json:"temperature_2m"`
	} `json:"current"`
}

// Charger les villes | Загрузить города
func GetCities(countryCode string, regionID int) ([]GeoCity, error) {

	apiURL := fmt.Sprintf(
		"https://api.placedb.org/v1/cities/%s/%d.json",
		countryCode, regionID,
	)

	client := http.Client{Timeout: 15 * time.Second}

	response, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API : %d", response.StatusCode)
	}

	var data CitiesResponse

	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data.Settlements, nil
}

// Charger les températures | Загрузить температуры
func GetRegionTemperatures(cities []GeoCity) ([]string, error) {

	result := make([]string, len(cities))

	if len(cities) == 0 {
		return result, nil
	}

	latitudes := make([]string, 0, len(cities))
	longitudes := make([]string, 0, len(cities))

	// Préparer les coordonnées | Подготовить координаты
	for _, city := range cities {
		latitudes = append(
			latitudes,
			strconv.FormatFloat(city.Latitude, 'f', 6, 64),
		)

		longitudes = append(
			longitudes,
			strconv.FormatFloat(city.Longitude, 'f', 6, 64),
		)
	}

	// Construire la requête | Создать запрос
	params := url.Values{}
	params.Set("latitude", strings.Join(latitudes, ","))
	params.Set("longitude", strings.Join(longitudes, ","))
	params.Set("current", "temperature_2m")

	apiURL := "https://api.open-meteo.com/v1/forecast?" +
		params.Encode()

	client := http.Client{Timeout: 8 * time.Second}

	response, err := client.Get(apiURL)
	if err != nil {
		return result, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return result, fmt.Errorf(
			"erreur météo : %d",
			response.StatusCode,
		)
	}

	// Lire le JSON | Прочитать JSON
	var raw json.RawMessage

	if err := json.NewDecoder(response.Body).Decode(&raw); err != nil {
		return result, err
	}

	var weather []RegionWeatherResponse

	// Une ville = objet | Один город = объект
	if len(raw) > 0 && raw[0] == '{' {

		var single RegionWeatherResponse

		if err := json.Unmarshal(raw, &single); err != nil {
			return result, err
		}

		weather = []RegionWeatherResponse{single}

	} else {

		// Plusieurs villes = tableau | Несколько городов = массив
		if err := json.Unmarshal(raw, &weather); err != nil {
			return result, err
		}
	}

	if len(weather) != len(cities) {
		return result, fmt.Errorf("nombre de villes météo incorrect")
	}

	// Formater les températures | Оформить температуры
	for i, item := range weather {

		if item.Current.Temperature2m != nil {
			result[i] = fmt.Sprintf(
				"%+.0f°C",
				*item.Current.Temperature2m,
			)
		}
	}

	return result, nil
}

// Page région | Страница региона
func regionPage(w http.ResponseWriter, r *http.Request) {

	country := strings.ToUpper(
		strings.TrimSpace(r.URL.Query().Get("country")),
	)

	validCode := regexp.MustCompile(`^[A-Z]{2}$`)

	if !validCode.MatchString(country) {
		http.Error(w, "Code pays invalide", http.StatusBadRequest)
		return
	}

	regionID, err := strconv.Atoi(r.URL.Query().Get("id"))

	if err != nil || regionID <= 0 {
		http.Error(w, "ID de région invalide", http.StatusBadRequest)
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))

	// Filtre population | Фильтр населения
	minPopulation := 0
	popText := r.URL.Query().Get("min_population")

	if popText != "" {
		minPopulation, err = strconv.Atoi(popText)

		if err != nil || minPopulation < 0 {
			http.Error(w, "Population invalide", http.StatusBadRequest)
			return
		}
	}

	// Villes par page | Городов на странице
	perPage := 10
	limitText := r.URL.Query().Get("per_page")

	if limitText != "" {
		perPage, err = strconv.Atoi(limitText)

		if err != nil ||
			(perPage != 10 && perPage != 20 && perPage != 30) {

			http.Error(w, "Nombre par page invalide", http.StatusBadRequest)
			return
		}
	}

	// Page actuelle | Текущая страница
	page := 1
	pageText := r.URL.Query().Get("page")

	if pageText != "" {
		page, err = strconv.Atoi(pageText)

		if err != nil || page < 1 {
			http.Error(w, "Page invalide", http.StatusBadRequest)
			return
		}
	}

	// Charger les villes | Загрузить города
	cities, err := GetCities(country, regionID)

	if err != nil {
		log.Println(err)
		http.Error(w, "Service indisponible", http.StatusBadGateway)
		return
	}

	// Filtrer les villes | Фильтровать города
	filtered := make([]GeoCity, 0)

	for _, city := range cities {

		nameOK := strings.Contains(
			strings.ToLower(city.Name),
			strings.ToLower(search),
		)

		populationOK := city.Population >= minPopulation

		if nameOK && populationOK {
			filtered = append(filtered, city)
		}
	}

	// Trier par population | Сортировать по населению
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Population > filtered[j].Population
	})

	// Calculer les pages | Рассчитать страницы
	total := len(filtered)
	totalPages := (total + perPage - 1) / perPage

	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * perPage
	end := start + perPage

	if end > total {
		end = total
	}

	visibleCities := filtered[start:end]

	// Charger seulement les températures visibles
	// Получаем температуру только видимых городов
	temperatures, weatherErr := GetRegionTemperatures(visibleCities)

	if weatherErr != nil {
		log.Println("Erreur températures :", weatherErr)
	}

	// Images décoratives | Декоративные картинки
	images := []string{
		"Sun.png",
		"cloudy.png",
		"rain.png",
		"snow.png",
	}

	// Vidéos décoratives | Декоративные видео
	videos := []string{
		"Sun.mp4",
		"clouds.mp4",
		"Rain.mp4",
		"snow.mp4",
	}

	// Préparer les cartes | Подготовить карточки
	cards := make([]CityCard, 0, len(visibleCities))

	for i, city := range visibleCities {

		index := (start + i) % len(videos)

		// Température indisponible | Нет температуры
		temperature := "—"

		if weatherErr == nil && temperatures[i] != "" {
			temperature = temperatures[i]
		}

		cards = append(cards, CityCard{
			GeoCity:      city,
			WeatherImage: "/static/images/weather/" + images[index],
			WeatherVideo: "/static/videos/weather/" + videos[index],
			Temperature:  temperature,
		})
	}

	// Garder les filtres | Сохранить фильтры
	makePageURL := func(number int) string {

		params := url.Values{}

		params.Set("country", country)
		params.Set("id", strconv.Itoa(regionID))
		params.Set("search", search)
		params.Set("min_population", strconv.Itoa(minPopulation))
		params.Set("per_page", strconv.Itoa(perPage))
		params.Set("page", strconv.Itoa(number))

		return "/region?" + params.Encode()
	}

	// Préparer le HTML | Подготовить HTML
	data := RegionPage{
		Country:       country,
		RegionID:      regionID,
		Cities:        cards,
		Total:         total,
		Search:        search,
		MinPopulation: minPopulation,
		Page:          page,
		TotalPages:    totalPages,
		PerPage:       perPage,
		HasPrevious:   page > 1,
		HasNext:       page < totalPages,
		PreviousURL:   makePageURL(page - 1),
		NextURL:       makePageURL(page + 1),
	}

	renderPage(w, "region.html", data)
}
