package main

import (
	"fmt"
	"strings"
)

// Génère un graphique SVG minimaliste pour les températures horaires
func GenerateTemperatureChart(times []string, temps []float64) string {
	// Vérifie qu'on a bien des heures et des températures à afficher
	if len(temps) == 0 || len(times) == 0 {
		return "<p>Aucune donnée disponible pour le graphique.</p>"
	}

	// Dimensions globales du SVG (le viewBox permet de redimensionner sans pixeliser)
	width := 650
	height := 210

	// Marges intérieures pour laisser de la place au titre, aux labels et à la courbe
	padX := 45
	padTop := 35
	padBottom := 35

	// Recherche des températures minimale et maximale pour adapter l'échelle verticale
	minTemp := temps[0]
	maxTemp := temps[0]
	for _, t := range temps {
		if t < minTemp {
			minTemp = t
		}
		if t > maxTemp {
			maxTemp = t
		}
	}

	// Évite une division par zéro si toutes les valeurs sont identiques
	if minTemp == maxTemp {
		maxTemp += 1.0
	}

	// Largeur et hauteur utiles de la zone de tracé
	plotWidth := float64(width - 2*padX)
	plotHeight := float64(height - padTop - padBottom)

	// Écart horizontal entre deux points consécutifs
	stepX := 0.0
	if len(temps) > 1 {
		stepX = plotWidth / float64(len(temps)-1)
	}

	// Structure temporaire pour garder les coordonnées et labels de chaque point
	type pt struct {
		x, y float64
		temp float64
		hour string
	}

	var points []pt
	var polyline []string

	// Calcule la position (X, Y) de chaque température sur le graphique
	for i, t := range temps {
		x := float64(padX) + float64(i)*stepX
		// En SVG, Y=0 est en haut : on soustrait donc la proportion depuis le bas
		y := float64(height-padBottom) - ((t-minTemp)/(maxTemp-minTemp))*plotHeight

		// Extrait l'heure (ex: "2026-12-09T14:00" -> "14h")
		hour := ""
		if i < len(times) && len(times[i]) >= 13 {
			hour = times[i][11:13] + "h"
		}

		points = append(points, pt{x: x, y: y, temp: t, hour: hour})
		polyline = append(polyline, fmt.Sprintf("%.1f,%.1f", x, y))
	}

	// Utilise strings.Builder pour assembler efficacement la chaîne SVG
	var sb strings.Builder

	// Balise d'ouverture du SVG avec style minimaliste
	sb.WriteString(fmt.Sprintf(`<svg viewBox="0 0 %d %d" width="100%%" height="auto" style="background: #f8fafc; border-radius: 10px; font-family: system-ui, sans-serif;">`, width, height))

	// Titre centré en haut du graphique
	sb.WriteString(fmt.Sprintf(`<text x="%d" y="20" font-size="13" font-weight="600" fill="#1e293b" text-anchor="middle">Températures sur 24h</text>`, width/2))

	// Ligne horizontale de base en bas de la zone de tracé
	sb.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#cbd5e1" stroke-width="1" />`, padX, height-padBottom, width-padX, height-padBottom))

	// Courbe reliant tous les points horaires
	sb.WriteString(fmt.Sprintf(`<polyline fill="none" stroke="#2563eb" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" points="%s" />`, strings.Join(polyline, " ")))

	// Ajoute un point, la valeur en °C et l'heure toutes les 4 heures (plus le dernier point)
	for i, p := range points {
		if i%4 == 0 || i == len(points)-1 {
			sb.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="3.5" fill="#2563eb" />`, p.x, p.y))
			sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-size="10" fill="#0f172a" text-anchor="middle">%.0f°</text>`, p.x, p.y-8, p.temp))
			sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-size="10" fill="#64748b" text-anchor="middle">%s</text>`, p.x, height-14, p.hour))
		}
	}

	// Ferme la balise SVG et renvoie le code généré
	sb.WriteString(`</svg>`)
	return sb.String()
}

// Génère un graphique SVG en barres minimaliste pour l'humidité horaire (%)
func GenerateHumidityChart(times []string, humidities []int) string {
	// Vérifie qu'on a bien des données à afficher
	if len(humidities) == 0 || len(times) == 0 {
		return "<p>Aucune donnée disponible pour l'humidité.</p>"
	}

	// Dimensions globales et marges intérieures du SVG
	width := 650
	height := 210
	padX := 45
	padTop := 35
	padBottom := 35

	plotWidth := float64(width - 2*padX)
	plotHeight := float64(height - padTop - padBottom)

	// On sélectionne 1 valeur toutes les 3 heures (8 barres sur 24h) pour que ce soit aéré
	type barItem struct {
		hour string
		val  int
	}
	var bars []barItem
	for i := 0; i < len(humidities) && i < 24; i += 3 {
		hour := ""
		if i < len(times) && len(times[i]) >= 13 {
			hour = times[i][11:13] + "h"
		}
		bars = append(bars, barItem{hour: hour, val: humidities[i]})
	}

	// Largeur d'un créneau et largeur d'une barre (60 % du créneau pour garder un espace)
	slotWidth := plotWidth / float64(len(bars))
	barWidth := slotWidth * 0.6

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<svg viewBox="0 0 %d %d" width="100%%" height="auto" style="background: #f8fafc; border-radius: 10px; font-family: system-ui, sans-serif;">`, width, height))

	// Titre du graphique
	sb.WriteString(fmt.Sprintf(`<text x="%d" y="20" font-size="13" font-weight="600" fill="#1e293b" text-anchor="middle">Humidité sur 24h (%%)</text>`, width/2))

	// Ligne horizontale de base (0 %)
	baseY := float64(height - padBottom)
	sb.WriteString(fmt.Sprintf(`<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#cbd5e1" stroke-width="1" />`, padX, baseY, width-padX, baseY))

	// Dessin de chaque barre (l'humidité va toujours de 0 à 100 %)
	for i, b := range bars {
		// Hauteur proportionnelle au pourcentage (max 100 %)
		barHeight := (float64(b.val) / 100.0) * plotHeight
		// Position X centrée dans son créneau
		x := float64(padX) + float64(i)*slotWidth + (slotWidth-barWidth)/2
		// Position Y du haut de la barre
		y := baseY - barHeight
		// Centre horizontal de la barre pour aligner les textes
		centerX := x + barWidth/2

		// Rectangle de la barre avec coins légèrement arrondis
		sb.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="#0ea5e9" />`, x, y, barWidth, barHeight))
		// Pourcentage affiché juste au-dessus de la barre
		sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-size="10" fill="#0f172a" text-anchor="middle">%d%%</text>`, centerX, y-6, b.val))
		// Heure affichée sous la ligne de base
		sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-size="10" fill="#64748b" text-anchor="middle">%s</text>`, centerX, height-14, b.hour))
	}

	sb.WriteString(`</svg>`)
	return sb.String()
}