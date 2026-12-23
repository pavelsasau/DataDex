# CampusLink-Explorer
# 🌍 CampusLink Explorer — Weather & Air Quality Explorer

## 1. Présentation du projet
* **Univers :** Découverte de la météo et de la qualité de l'air dans les grandes villes du monde via une carte interactive.
* **Public visé :** Les étudiants de CampusLink souhaitant consulter rapidement le climat mondial.

### Fonctionnalités réalisées
* **Socle :**
  * [Liste tes pages : Accueil, Recherche/Catalogue, Fiche ville, À propos, Page d'erreur]
  * [Décris le traitement en Go : recherche sur 2 propriétés, filtres combinables, tri, pagination 10/20/30]
  * [Décris les visualisations : graphique SVG de température généré par le serveur]
  * [Décris la gestion des erreurs : codes 400, 404, 502]
  * [Deux graphiques SVG de types différents (courbe pour la température, barres pour l'humidité)]

---

## 2. Prérequis et lancement (depuis un clone propre)
* **Prérequis :** Go 1.22 ou supérieur (bibliothèque standard uniquement, aucun framework externe).

```bash
# 1. Cloner le dépôt
git clone [URL de votre dépôt GitHub]

# 2. Entrer dans le dossier du projet
cd [Nom de votre dossier]

# 3. Lancer le serveur
go run .

# 4. Ouvrir ensuite un navigateur à l'adresse :
http://localhost:8080
```

## 3. Liste des routes de l'application

| Route | Paramètres (Query / Path) | Description |
| :--- | :--- | :--- |
| `GET /` | Aucun | la page d'accueil sert de page de bienvenue et de court déscriptif de notre cite, la carte interactive sert a chercher et voir toutes les meteo a travert le monde meme si on ne connais pas le nom de la ville que l'on cherche, elle dispose de la posibiliter de zoomer et se deplacer facilement |
| `GET /search` | `city`, `country`, `min_temp`, `sort`, `page`, `per_page` | la fonction de recherche permet de chercher directement la ville que l'on souhaite sans passer par la recherche au milieu de toutes les autre ville de la region du pays voulus, avec plusieur page de 10 ville |
| `GET /city` | `name`, `country`, `lat`, `lon` | la page de la ville choisis donne la Latitude et Longitude de la ville, la Température actuelle, l'Humidité relative, la Vitesse du vent, l'Évolution des Températures sur 24h, l'Humidité sur 24h (en %) et la Qualité de l'air
---

## 4. API utilisées et source des données
Toutes les données proviennent des API publiques et gratuites **Open-Meteo** (sans clé d'API requise) :
1. **Geocoding API :** `https://geocoding-api.open-meteo.com/v1/search` — Recherche des villes par nom et récupère leurs informations géographiques (pays, latitude, longitude) nécessaires pour interroger les autres API.
2. **Weather Forecast API :** `https://api.open-meteo.com/v1/forecast` — Fournit la météo actuelle (température, humidité, vent) et les séries horaires (température et humidité sur plusieurs heures) utilisées pour afficher la fiche ville et tracer les graphiques SVG
3. **Air Quality API :** `https://air-quality-api.open-meteo.com/v1/air-quality` — Fournit les données sur la qualité de l'air (notamment l'indice européen AQI et les polluants atmosphériques) à partir des coordonnées de la ville.

*Source des données : [Open-Meteo](https://open-meteo.com/) (citée dans le pied de page).*

---

## 5. Scénario de test (10 cas minimum)

| # | Requête / Action | Situation | Résultat attendu | Résultat obtenu |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `GET /` | Accès à l'accueil | Affichage de la carte et de la barre de recherche (200) | OK  |
| 2 | `GET /search?city=Paris` | Recherche valide | Affichage des résultats correspondants (200) |  OK  |
| 3 | `GET /search?city=Xyzville` | **Cas sans résultat** | Message indiquant qu'aucune ville n'a été trouvée |OK|
| 4 | `GET /search?city=a` | **Paramètre invalide** (trop court) | Erreur HTTP 400 | OK |
| 5 | `GET /city?name=Paris&country=France&lat=999&lon=2` | **Paramètre invalide** (latitude hors bornes) | Erreur HTTP 400 | OK |
| 6 | `GET /page-inexistante` | **Adresse inconnue** | Page d'erreur HTTP 404 | OK  |
| 7 | `GET /city?name=Paris&country=France&lat=48.85&lon=2.35` | **API coupée** (réseau coupé ou API indisponible) | Erreur propre HTTP 502 sans crash du serveur | OK  |
| 8 | `GET /search?city=a&country=France&min_temp=10` | **Filtres combinés** | Résultats filtrés, valeurs conservées dans le formulaire | Ok |
| 9 | `GET /search?city=a&sort=name_desc&page=2&per_page=10` | **Tri et pagination** | Page 2 affichée en gardant le tri, la recherche et les filtres | OK |
| 10 | `GET /city?name=Tokyo&country=Japon&lat=35.67&lon=139.65` | **Visualisation SVG** | Affichage de la météo,  de l'AQI et des graphiques SVG | OK  |

---

## 6. Répartition du travail et usage de l'IA

### Qui a fait quoi
* **[Pavel SASAU] (Option 1 — Frontend & Carte) :** [Liste de ce qu'il a fait : HTML, CSS, carte SVG interactive, API Geocoding, responsive]
* **[Erwann BEVEN] (Option 2 — Backend & API) :** [Liste de ce que j'ai fait : serveur Go, routes, API Forecast et Air Quality, recherche/filtres/tri/pagination en Go, graphiques SVG, gestion des erreurs]

### Usage de l'IA
* **Ce qui a été demandé à l'IA :** [Ce que nous avons demandé : aide sur les structs/routes Go, génération des graphiques SVG, explications, présentation du site]
* **Ce qui a été vérifié par l'équipe :** [Ce que nous avons vérifié : adaptation au code réel, compilation `go run .`, test des routes et des cas d'erreur...]

## Projet réaliser par PAVEL SASAU et ERWANN BEVEN