package main // Paquet principal | Главный пакет

import (
	"log"      // Journal | Журнал ошибок
	"net/http" // HTTP | Запросы
	"net/url"  // URL | Адреса
	"regexp"   // Validation | Проверка
	"sort"     // Tri | Сортировка
	"strconv"  // Conversion | Преобразование
	"strings"  // Texte | Текст
	"sync"     // Requêtes parallèles | Параллельные запросы
)

// Carte de région | Карточка региона
type RegionCard struct {
	GeoRegion
	WeatherImage string // Image météo | Иконка
	WeatherVideo string // Vidéo météo | Видео
	Temperature  string // Température | Температура
}

// Données de la page | Данные страницы
type CountryPage struct {
	Code        string
	Regions     []RegionCard
	Page        int
	TotalPages  int
	HasPrevious bool
	HasNext     bool
	PreviousURL string
	NextURL     string
}

// Page du pays | Страница страны
func countryPage(w http.ResponseWriter, r *http.Request) {

	// Lire le code pays | Получить код страны
	code := strings.ToUpper(
		strings.TrimSpace(r.URL.Query().Get("code")),
	)

	// Valider le code | Проверить код
	validCode := regexp.MustCompile(`^[A-Z]{2}$`)

	if !validCode.MatchString(code) {
		http.Error(w, "Code pays invalide", http.StatusBadRequest)
		return
	}

	// Lire le numéro de page | Получить номер страницы
	page := 1
	pageText := r.URL.Query().Get("page")

	if pageText != "" {
		parsedPage, err := strconv.Atoi(pageText)

		if err != nil || parsedPage < 1 {
			http.Error(w, "Page invalide", http.StatusBadRequest)
			return
		}

		page = parsedPage
	}

	// Charger les régions | Загрузить регионы
	regions, err := GetRegions(code)

	if err != nil {
		log.Println("Erreur régions :", err)
		http.Error(
			w,
			"Service géographique indisponible",
			http.StatusBadGateway,
		)
		return
	}

	// Trier par population | Сортировать по населению
	sort.Slice(regions, func(i, j int) bool {
		return regions[i].Population > regions[j].Population
	})

	// Pagination : 9 régions | Пагинация: 9 регионов
	perPage := 9
	total := len(regions)

	// Calculer le nombre de pages | Рассчитать число страниц
	totalPages := (total + perPage - 1) / perPage

	if totalPages == 0 {
		totalPages = 1
	}

	// Corriger la page trop grande | Исправить слишком большой номер
	if page > totalPages {
		page = totalPages
	}

	// Calculer les limites | Рассчитать границы
	start := (page - 1) * perPage
	end := start + perPage

	if end > total {
		end = total
	}

	// Régions de cette page | Регионы текущей страницы
	visibleRegions := regions[start:end]

	// Images décoratives | Декоративные иконки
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
	cards := make([]RegionCard, len(visibleRegions))

	for i, region := range visibleRegions {

		// Continuer l'alternance entre les pages
		// Продолжать чередование между страницами
		index := (start + i) % len(videos)

		cards[i] = RegionCard{
			GeoRegion:    region,
			WeatherImage: "/static/images/weather/" + images[index],
			WeatherVideo: "/static/videos/weather/" + videos[index],
			Temperature:  "—",
		}
	}

	// Trouver une ville représentative
	// Найти город-представитель региона
	representativeCities := make([]GeoCity, len(visibleRegions))
	available := make([]bool, len(visibleRegions))

	var wg sync.WaitGroup

	// Maximum 4 requêtes simultanées
	// Максимум 4 запроса одновременно
	limiter := make(chan struct{}, 4)

	for i, region := range visibleRegions {

		wg.Add(1)

		go func(i int, region GeoRegion) {
			defer wg.Done()

			limiter <- struct{}{}
			defer func() {
				<-limiter
			}()

			// Charger les villes | Загрузить города
			cities, err := GetCities(code, region.ID)

			if err != nil {
				log.Println("Erreur villes :", region.Name, err)
				return
			}

			if len(cities) == 0 {
				return
			}

			// Ville la plus peuplée | Самый населённый город
			mainCity := cities[0]

			for _, city := range cities[1:] {
				if city.Population > mainCity.Population {
					mainCity = city
				}
			}

			representativeCities[i] = mainCity
			available[i] = true

		}(i, region)
	}

	// Attendre les requêtes | Дождаться запросов
	wg.Wait()

	// Préparer les coordonnées | Подготовить координаты
	selectedCities := make([]GeoCity, 0)
	selectedIndexes := make([]int, 0)

	for i, ok := range available {

		if ok {
			selectedCities = append(
				selectedCities,
				representativeCities[i],
			)

			selectedIndexes = append(
				selectedIndexes,
				i,
			)
		}
	}

	// Charger les températures | Загрузить температуры
	// Fonction déjà présente dans region.go
	// Функция уже есть в region.go
	temperatures, weatherErr := GetRegionTemperatures(selectedCities)

	if weatherErr != nil {
		log.Println("Erreur températures :", weatherErr)
	} else {

		// Associer chaque température à sa région
		// Связать температуру с регионом
		for j, index := range selectedIndexes {

			if temperatures[j] != "" {
				cards[index].Temperature = temperatures[j]
			}
		}
	}

	// Créer les liens de pagination | Создать ссылки страниц
	makePageURL := func(number int) string {

		params := url.Values{}

		params.Set("code", code)
		params.Set("page", strconv.Itoa(number))

		return "/country?" + params.Encode()
	}

	// Préparer le HTML | Подготовить HTML
	data := CountryPage{
		Code:        code,
		Regions:     cards,
		Page:        page,
		TotalPages:  totalPages,
		HasPrevious: page > 1,
		HasNext:     page < totalPages,
		PreviousURL: makePageURL(page - 1),
		NextURL:     makePageURL(page + 1),
	}

	// Afficher la page | Показать страницу
	renderPage(w, "country.html", data)
}
