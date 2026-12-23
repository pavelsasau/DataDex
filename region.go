package main // Paquet principal | Главный пакет

import (
	"encoding/json" // JSON | Чтение данных JSON
	"fmt"           // Texte | Форматирование текста
	"log"           // Journal | Сообщения об ошибках
	"net/http"      // HTTP | Работа с запросами
	"net/url"       // URL | Создание адресов
	"regexp"        // Validation | Проверка кода страны
	"sort"          // Tri | Сортировка городов
	"strconv"       // Conversion | Преобразование чисел
	"strings"       // Texte | Работа с текстом
	"time"          // Temps | Время ожидания
)

// Ville | Город
type GeoCity struct {
	Name       string  `json:"name"`       // Nom | Название
	Latitude   float64 `json:"lat"`        // Latitude | Широта
	Longitude  float64 `json:"lon"`        // Longitude | Долгота
	Population int     `json:"population"` // Population | Население
}

// Réponse de l'API | Ответ API городов
type CitiesResponse struct {
	Settlements []GeoCity `json:"settlements"` // Villes | Города
}

// Carte de ville | Карточка города
type CityCard struct {
	GeoCity            // Informations de la ville | Данные города
	Temperature string // Température | Температура
}

// Données de la page | Данные страницы
type RegionPage struct {
	Country       string     // Pays | Код страны
	RegionID      int        // Région | ID региона
	Cities        []CityCard // Villes | Карточки городов
	Total         int        // Résultats | Количество результатов
	Search        string     // Recherche | Текст поиска
	MinPopulation int        // Population minimale | Минимальное население
	Page          int        // Page actuelle | Текущая страница
	TotalPages    int        // Nombre de pages | Количество страниц
	PerPage       int        // Villes par page | Городов на странице
	HasPrevious   bool       // Page précédente | Есть предыдущая страница
	HasNext       bool       // Page suivante | Есть следующая страница
	PreviousURL   string     // Lien précédent | Ссылка назад
	NextURL       string     // Lien suivant | Ссылка вперёд
}

// Réponse météo | Ответ API погоды
type RegionWeatherResponse struct {
	Current struct {
		Temperature2m *float64 `json:"temperature_2m"`
	} `json:"current"`
}

// Charger les villes | Загрузить города региона
func GetCities(countryCode string, regionID int) ([]GeoCity, error) {

	// Adresse de l'API | Адрес API
	apiURL := fmt.Sprintf(
		"https://api.placedb.org/v1/cities/%s/%d.json",
		countryCode,
		regionID,
	)

	client := http.Client{Timeout: 15 * time.Second} // Délai | Время ожидания

	response, err := client.Get(apiURL) // Requête | Запрос

	if err != nil {
		return nil, err
	}

	defer response.Body.Close() // Fermer la réponse | Закрыть ответ

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API : %d", response.StatusCode)
	}

	var data CitiesResponse // Données des villes | Данные городов

	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data.Settlements, nil
}

// Charger les températures | Загрузить температуры городов
func GetRegionTemperatures(cities []GeoCity) ([]string, error) {

	result := make([]string, len(cities)) // Résultats | Температуры

	if len(cities) == 0 {
		return result, nil
	}

	latitudes := make([]string, 0, len(cities))  // Latitudes | Широты
	longitudes := make([]string, 0, len(cities)) // Longitudes | Долготы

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

	// Préparer les paramètres météo | Подготовить параметры погоды
	params := url.Values{}

	params.Set("latitude", strings.Join(latitudes, ","))
	params.Set("longitude", strings.Join(longitudes, ","))
	params.Set("current", "temperature_2m")

	apiURL := "https://api.open-meteo.com/v1/forecast?" + params.Encode()

	client := http.Client{Timeout: 8 * time.Second} // Délai | Время ожидания

	response, err := client.Get(apiURL) // Requête météo | Запрос погоды

	if err != nil {
		return result, err
	}

	defer response.Body.Close() // Fermer la réponse | Закрыть ответ

	if response.StatusCode != http.StatusOK {
		return result, fmt.Errorf("erreur météo : %d", response.StatusCode)
	}

	// Lire le JSON | Прочитать JSON
	var raw json.RawMessage

	if err := json.NewDecoder(response.Body).Decode(&raw); err != nil {
		return result, err
	}

	var weather []RegionWeatherResponse // Données météo | Данные погоды

	// Une ville = objet JSON | Один город = объект JSON
	if len(raw) > 0 && raw[0] == '{' {
		var single RegionWeatherResponse

		if err := json.Unmarshal(raw, &single); err != nil {
			return result, err
		}

		weather = []RegionWeatherResponse{single}

	} else {
		// Plusieurs villes = tableau JSON | Несколько городов = массив JSON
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

// Page de région | Страница региона
func regionPage(w http.ResponseWriter, r *http.Request) {

	// Lire le code du pays | Получить код страны
	country := strings.ToUpper(
		strings.TrimSpace(r.URL.Query().Get("country")),
	)

	validCode := regexp.MustCompile(`^[A-Z]{2}$`) // Validation | Проверка

	if !validCode.MatchString(country) {
		http.Error(w, "Code pays invalide", http.StatusBadRequest)
		return
	}

	// Lire l'identifiant de la région | Получить ID региона
	regionID, err := strconv.Atoi(r.URL.Query().Get("id"))

	if err != nil || regionID <= 0 {
		http.Error(w, "ID de région invalide", http.StatusBadRequest)
		return
	}

	// Lire la recherche | Получить текст поиска
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	// Lire la population minimale | Получить минимальное население
	minPopulation := 0
	popText := r.URL.Query().Get("min_population")

	if popText != "" {
		minPopulation, err = strconv.Atoi(popText)

		if err != nil || minPopulation < 0 {
			http.Error(w, "Population invalide", http.StatusBadRequest)
			return
		}
	}

	// Lire le nombre de villes par page | Получить число городов на странице
	perPage := 10
	limitText := r.URL.Query().Get("per_page")

	if limitText != "" {
		perPage, err = strconv.Atoi(limitText)

		if err != nil || (perPage != 10 && perPage != 20 && perPage != 30) {
			http.Error(w, "Nombre par page invalide", http.StatusBadRequest)
			return
		}
	}

	// Lire le numéro de page | Получить номер страницы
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
		log.Println("Erreur villes :", err)
		http.Error(w, "Service indisponible", http.StatusBadGateway)
		return
	}

	// Filtrer les villes | Отфильтровать города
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

	// Choisir les villes visibles | Выбрать города текущей страницы
	start := (page - 1) * perPage
	end := start + perPage

	if end > total {
		end = total
	}

	visibleCities := filtered[start:end]

	// Charger les températures | Загрузить температуры видимых городов
	temperatures, weatherErr := GetRegionTemperatures(visibleCities)

	if weatherErr != nil {
		log.Println("Erreur températures :", weatherErr)
	}

	// Préparer les cartes | Подготовить карточки городов
	cards := make([]CityCard, 0, len(visibleCities))

	for i, city := range visibleCities {
		temperature := "—" // Valeur par défaut | Если температура недоступна

		if weatherErr == nil && temperatures[i] != "" {
			temperature = temperatures[i]
		}

		cards = append(cards, CityCard{
			GeoCity:     city,
			Temperature: temperature,
		})
	}

	// Créer les liens de pagination | Создать ссылки страниц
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

	// Préparer les données HTML | Подготовить данные для HTML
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

	// Afficher la page | Показать страницу
	renderPage(w, "region.html", data)
}
