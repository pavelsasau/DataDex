package main // Paquet principal | Главный пакет

import (
	"html/template" // HTML | Работа с HTML-шаблонами
	"log"           // Journal | Сообщения в терминале
	"math"          // Mathématiques | Проверка чисел
	"net/http"      // HTTP | Сервер и запросы
	"strconv"       // Conversion | Преобразование чисел
	"strings"       // Texte | Работа с текстом
	"fmt"
)

var favStore *FavoriteStore

// Démarrer le serveur | Запустить сервер
func main() {

	// Initialiser le fichier de favoris partagés
	store, err := NewFavoriteStore("data/favorites.json")
	if err != nil {
    	log.Fatal("Erreur initialisation favoris :", err)
	}
	favStore = store

	// Définir les pages | Подключить страницы
	http.HandleFunc("/", homePage)           // Accueil | Главная страница
	http.HandleFunc("/explore", explorePage) // Carte | Страница карты
	http.HandleFunc("/search", searchPage)   // Recherche | Поиск городов
	http.HandleFunc("/city", cityPage)       // Ville | Страница города
	http.HandleFunc("/country", countryPage) // Pays | Страница страны
	http.HandleFunc("/region", regionPage)   // Région | Страница региона
	http.HandleFunc("/map.svg", mapPage)     // Carte SVG | SVG-карта
	http.HandleFunc("/favoris", favoritesPage)
	http.HandleFunc("/favoris/ajouter", addFavoriteHandler)
	http.HandleFunc("/favoris/supprimer", removeFavoriteHandler)

	// Fichiers CSS, images et autres | CSS, изображения и другие файлы
	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	// Adresse du serveur | Адрес сервера
	log.Println("Serveur : http://localhost:8080")

	// Démarrer le serveur | Запустить сервер
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Afficher une page HTML | Показать HTML-страницу
func renderPage(w http.ResponseWriter, file string, data any) {

	// Charger le fichier HTML | Загрузить HTML-файл
	tmpl, err := template.ParseFiles("templates/" + file)

	if err != nil {
		log.Println(err)
		http.Error(w, "Erreur du serveur", http.StatusInternalServerError)
		return
	}

	// Définir le type de réponse | Указать тип ответа
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Envoyer la page au navigateur | Отправить страницу в браузер
	if err := tmpl.Execute(w, data); err != nil {
		log.Println(err)
	}
}

// Page d'accueil | Главная страница
func homePage(w http.ResponseWriter, r *http.Request) {

	// Vérifier l'adresse | Проверить адрес
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Afficher la page | Показать страницу
	renderPage(w, "index.html", nil)
}

// Recherche de villes | Поиск городов
func searchPage(w http.ResponseWriter, r *http.Request) {

	// Lire la recherche | Получить название города
	cityName := strings.TrimSpace(r.URL.Query().Get("city"))

	// Vérifier le nom | Проверить название города
	if len([]rune(cityName)) < 2 {
		http.Error(w, "Nom de ville invalide", http.StatusBadRequest)
		return
	}

	// Chercher les villes | Найти города через API
	cities, err := SearchCity(cityName)

	if err != nil {
		log.Println(err)
		http.Error(w, "Erreur du service de recherche", http.StatusBadGateway)
		return
	}

	// Préparer les coordonnées | Подготовить координаты городов
	geoCities := make([]GeoCity, 0, len(cities))

	for _, city := range cities {
		geoCities = append(geoCities, GeoCity{
			Name:      city.Name,
			Latitude:  city.Latitude,
			Longitude: city.Longitude,
		})
	}

	// Charger les températures | Загрузить температуры
	temperatures, weatherErr := GetRegionTemperatures(geoCities)

	if weatherErr != nil {
		log.Println("Erreur températures recherche :", weatherErr)
	}

	// Carte de recherche | Карточка результата поиска
	type SearchCard struct {
		City               // Informations de la ville | Данные города
		Temperature string // Température | Температура
	}

	// Préparer les cartes | Подготовить карточки
	cards := make([]SearchCard, 0, len(cities))

	for i, city := range cities {

		temperature := "—" // Valeur par défaut | Если температура недоступна

		if weatherErr == nil && i < len(temperatures) && temperatures[i] != "" {
			temperature = temperatures[i]
		}

		cards = append(cards, SearchCard{
			City:        city,
			Temperature: temperature,
		})
	}

	// Préparer les données HTML | Подготовить данные для HTML
	data := struct {
		Query  string
		Cities []SearchCard
	}{
		Query:  cityName,
		Cities: cards,
	}

	// Afficher les résultats | Показать результаты поиска
	renderPage(w, "search.html", data)
}

// Page de ville | Страница города
func cityPage(w http.ResponseWriter, r *http.Request) {

	// Lire le nom et le pays | Получить название города и страну
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	country := strings.TrimSpace(r.URL.Query().Get("country"))

	// Lire les coordonnées | Получить координаты
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, errLon := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)

	// Vérifier les données | Проверить полученные данные
	if name == "" || country == "" || errLat != nil || errLon != nil ||
		math.IsNaN(lat) || math.IsNaN(lon) ||
		math.IsInf(lat, 0) || math.IsInf(lon, 0) ||
		lat < -90 || lat > 90 || lon < -180 || lon > 180 {

		http.Error(w, "Paramètres invalides", http.StatusBadRequest)
		return
	}

	// Charger la météo | Загрузить данные погоды
	weather, err := GetWeatherData(lat, lon)

	if err != nil {
		log.Println("Erreur météo :", err)
		http.Error(
			w,
			"Erreur lors de la récupération de la météo",
			http.StatusBadGateway,
		)
		return
	}

	// Charger la qualité de l'air | Загрузить данные о качестве воздуха
	airQuality, err := GetAirQualityData(lat, lon)

	if err != nil {
		log.Println("Erreur qualité de l'air :", err)
	}

	// Préparer les graphiques pour 24 heures | Подготовить графики на 24 часа
	maxHours := 24

	// Vérifier les heures disponibles | Проверить количество часов
	if len(weather.Hourly.Time) < maxHours {
		maxHours = len(weather.Hourly.Time)
	}

	// Vérifier les températures disponibles | Проверить количество температур
	if len(weather.Hourly.Temperature2m) < maxHours {
		maxHours = len(weather.Hourly.Temperature2m)
	}

	// Vérifier les valeurs d'humidité | Проверить количество значений влажности
	if len(weather.Hourly.RelativeHumidity2m) < maxHours {
		maxHours = len(weather.Hourly.RelativeHumidity2m)
	}

	// Créer le graphique de température | Создать график температуры
	svgString := GenerateTemperatureChart(
		weather.Hourly.Time[:maxHours],
		weather.Hourly.Temperature2m[:maxHours],
	)

	// Créer le graphique d'humidité | Создать график влажности
	humiditySVGString := GenerateHumidityChart(
		weather.Hourly.Time[:maxHours],
		weather.Hourly.RelativeHumidity2m[:maxHours],
	)

	// Préparer les données de la page | Подготовить данные страницы
	data := struct {
		Name             string
		Country          string
		Latitude         float64
		Longitude        float64
		Weather          *WeatherResponse
		AirQuality       *AirQualityResponse
		ChartSVG         template.HTML
		HumidityChartSVG template.HTML
	}{
		Name:             name,
		Country:          country,
		Latitude:         lat,
		Longitude:        lon,
		Weather:          weather,
		AirQuality:       airQuality,
		ChartSVG:         template.HTML(svgString),
		HumidityChartSVG: template.HTML(humiditySVGString),
	}

	// Afficher la page de ville | Показать страницу города
	renderPage(w, "city.html", data)
}

// Page d'exploration | Страница карты
func explorePage(w http.ResponseWriter, r *http.Request) {

	// Vérifier l'adresse | Проверить адрес
	if r.URL.Path != "/explore" {
		http.NotFound(w, r)
		return
	}

	// Afficher la carte | Показать страницу карты
	renderPage(w, "explore.html", nil)
}

// Page des favoris | Страница избранного
func favoritesPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	items, err := favStore.GetAll()
	if err != nil {
		log.Println("Erreur lecture favoris :", err)
		http.Error(w, "Erreur lors du chargement des favoris", http.StatusInternalServerError)
		return
	}

	data := struct {
		Title     string
		Favorites []FavoriteItem
	}{
		Title:     "Favoris",
		Favorites: items,
	}

	renderPage(w, "favorites.html", data)
}

// Ajouter une ville aux favoris | Добавить город в избранное
func addFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	country := strings.TrimSpace(r.FormValue("country"))
	lat, errLat := strconv.ParseFloat(r.FormValue("lat"), 64)
	lon, errLon := strconv.ParseFloat(r.FormValue("lon"), 64)

	if name == "" || country == "" || errLat != nil || errLon != nil ||
		math.IsNaN(lat) || math.IsNaN(lon) ||
		math.IsInf(lat, 0) || math.IsInf(lon, 0) ||
		lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		http.Error(w, "Paramètres de favori invalides", http.StatusBadRequest)
		return
	}

	id := fmt.Sprintf("%s|%s", strings.ToLower(name), strings.ToLower(country))
	item := FavoriteItem{
		ID:        id,
		Name:      name,
		Country:   country,
		Latitude:  lat,
		Longitude: lon,
	}

	if err := favStore.Add(item); err != nil {
		log.Println("Erreur ajout favori :", err)
		http.Error(w, "Impossible d'ajouter le favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

// Supprimer une ville des favoris | Удалить город из избранного
func removeFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		http.Error(w, "Identifiant de favori manquant", http.StatusBadRequest)
		return
	}

	if err := favStore.Remove(id); err != nil {
		log.Println("Erreur suppression favori :", err)
		http.Error(w, "Impossible de supprimer le favori", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}