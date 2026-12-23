package main // Paquet principal | Главный пакет

import (
	"log"      // Journal | Журнал ошибок
	"net/http" // HTTP | Работа с запросами
	"net/url"  // URL | Создание адресов
	"regexp"   // Validation | Проверка кода страны
	"sort"     // Tri | Сортировка
	"strconv"  // Conversion | Преобразование чисел
	"strings"  // Texte | Работа с текстом
	"sync"     // Parallélisme | Параллельные запросы
)

// Carte de région | Карточка региона
type RegionCard struct {
	GeoRegion          // Informations de la région | Данные региона
	Temperature string // Température | Температура
}

// Données de la page | Данные страницы
type CountryPage struct {
	Code        string       // Code pays | Код страны
	Regions     []RegionCard // Régions | Список регионов
	Page        int          // Page actuelle | Текущая страница
	TotalPages  int          // Nombre de pages | Количество страниц
	HasPrevious bool         // Page précédente | Есть предыдущая страница
	HasNext     bool         // Page suivante | Есть следующая страница
	PreviousURL string       // Lien précédent | Ссылка назад
	NextURL     string       // Lien suivant | Ссылка вперёд
}

// Page du pays | Страница страны
func countryPage(w http.ResponseWriter, r *http.Request) {

	// Lire le code du pays | Получить код страны
	code := strings.ToUpper(
		strings.TrimSpace(r.URL.Query().Get("code")),
	)

	// Vérifier le code du pays | Проверить код страны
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
		http.Error(w, "Service géographique indisponible", http.StatusBadGateway)
		return
	}

	// Trier par population | Сортировать по населению
	sort.Slice(regions, func(i, j int) bool {
		return regions[i].Population > regions[j].Population
	})

	// Calculer les pages | Рассчитать страницы
	perPage := 9
	total := len(regions)
	totalPages := (total + perPage - 1) / perPage

	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	// Choisir les régions visibles | Выбрать регионы текущей страницы
	start := (page - 1) * perPage
	end := start + perPage

	if end > total {
		end = total
	}

	visibleRegions := regions[start:end]

	// Préparer les cartes | Подготовить карточки
	cards := make([]RegionCard, len(visibleRegions))

	for i, region := range visibleRegions {
		cards[i] = RegionCard{
			GeoRegion:   region,
			Temperature: "—",
		}
	}

	// Préparer les villes principales | Подготовить главные города
	representativeCities := make([]GeoCity, len(visibleRegions))
	available := make([]bool, len(visibleRegions))

	var wg sync.WaitGroup // Attendre les requêtes | Ожидать запросы

	limiter := make(chan struct{}, 4) // Maximum 4 requêtes | Максимум 4 запроса

	for i, region := range visibleRegions {

		wg.Add(1) // Ajouter une tâche | Добавить задачу

		go func(i int, region GeoRegion) {
			defer wg.Done() // Terminer la tâche | Завершить задачу

			limiter <- struct{}{} // Prendre une place | Занять место

			defer func() {
				<-limiter // Libérer la place | Освободить место
			}()

			// Charger les villes | Загрузить города региона
			cities, err := GetCities(code, region.ID)

			if err != nil {
				log.Println("Erreur villes :", region.Name, err)
				return
			}

			if len(cities) == 0 {
				return
			}

			// Chercher la ville la plus peuplée | Найти самый населённый город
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

	wg.Wait() // Attendre les résultats | Дождаться результатов

	// Préparer les villes pour la météo | Подготовить города для погоды
	selectedCities := make([]GeoCity, 0)
	selectedIndexes := make([]int, 0)

	for i, ok := range available {
		if ok {
			selectedCities = append(selectedCities, representativeCities[i])
			selectedIndexes = append(selectedIndexes, i)
		}
	}

	// Charger les températures | Загрузить температуры
	temperatures, weatherErr := GetRegionTemperatures(selectedCities)

	if weatherErr != nil {
		log.Println("Erreur températures :", weatherErr)
	} else {
		// Associer les températures aux régions | Добавить температуру регионам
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

	// Préparer les données HTML | Подготовить данные для HTML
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
