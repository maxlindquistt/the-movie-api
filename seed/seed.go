package seed

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"api-assignment/config"
	"api-assignment/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedDatabase() {
	// Connect to database
	config.ConnectDatabase()

	// Auto-migrate tables
	config.DB.AutoMigrate(&models.Movie{}, &models.Credit{}, &models.Rating{}, &models.User{})

	// Seed all datasets
	seedMovies()
	seedCredits()
	seedRatings()
}

// ----------------- Seed Movies -----------------
func seedMovies() {
	file, err := os.Open("data/movies_metadata.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	var movies []models.Movie
	rowIndex := 0

	for {

		row, err := reader.Read()
		if err != nil {
			break
		}

		if rowIndex == 0 {
			rowIndex++
			continue // skip header
		}

		// Some rows in movies_metadata.csv are malformed/short because of quoting issues.
		// Guard all fixed-index access to avoid panics.
		if len(row) < 24 {
			fmt.Printf("Skipping movie row %d: expected >=24 columns, got %d\n", rowIndex, len(row))
			rowIndex++
			continue
		}

		movie := models.Movie{
			ID:                  rowIndex,
			Title:               row[8],
			Overview:            row[9],
			ReleaseDate:         row[14],
			Runtime:             parseFloat(row[16]),
			Budget:              parseFloat(row[2]),
			Revenue:             parseFloat(row[15]),
			VoteAverage:         parseFloat(row[22]),
			VoteCount:           parseInt(row[23]),
			OriginalLanguage:    row[7],
			IMDBID:              row[6],
			ProductionCompanies: row[12],
			Genres:              row[3],
		}

		movies = append(movies, movie)
		rowIndex++
	}

	if err := config.DB.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(movies, 1000).Error; err != nil {
		panic(err)
	}
}

// ----------------- Seed Credits -----------------
func seedCredits() {
	file, err := os.Open("data/credits.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var credits []models.Credit
	rowIndex := 0
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if rowIndex == 0 {
			rowIndex++
			continue // skip header
		}

		// Find last comma (movie_id)
		lastComma := strings.LastIndex(line, ",")
		if lastComma == -1 {
			continue
		}

		castCrewPart := line[:lastComma] // cast + crew JSON
		idPart := line[lastComma+1:]

		id, err := strconv.Atoi(idPart)
		if err != nil {
			continue
		}

		credit := models.Credit{
			ID:   id,
			Cast: castCrewPart,
			Crew: "",
		}

		credits = append(credits, credit)
		rowIndex++
	}

	if err := config.DB.Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(credits, 1000).Error; err != nil {
		panic(err)
	}
}

// ----------------- Seed Ratings -----------------
func seedRatings() {
	if err := config.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.Rating{}).Error; err != nil {
		panic(err)
	}

	file, err := os.Open("data/ratings_small.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	var ratings []models.Rating
	rowIndex := 0

	for {
		row, err := reader.Read()
		if err != nil {
			break
		}

		if rowIndex == 0 {
			rowIndex++
			continue
		}

		if len(row) < 4 {
			continue
		}

		r := models.Rating{
			UserID:    parseInt(row[0]),
			MovieID:   parseInt(row[1]),
			Rating:    parseFloat(row[2]),
			Timestamp: parseInt64(row[3]),
		}

		ratings = append(ratings, r)
		rowIndex++
	}

	if err := config.DB.CreateInBatches(ratings, 1000).Error; err != nil {
		panic(err)
	}
}

// ----------------- Helper Functions -----------------
func parseInt(s string) int {
	if s == "" {
		return 0
	}
	v, _ := strconv.Atoi(s)
	return v
}

func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func parseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
