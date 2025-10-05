package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"example/data-access/album"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

func main() {
	listArtist := flag.String("list-artist", "", "List albums by artist name")
	getByID := flag.Int64("get-by-id", 0, "Get album by ID")
	getAll := flag.Bool("get-all", false, "List All Albums")
	addTitle := flag.String("add-title", "", "Title of album to add")
	addArtist := flag.String("add-artist", "", "Artist of album to add")
	addPrice := flag.Float64("add-price", 0, "Price of album to add")
	flag.Parse()
	// Capture connection properties.
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	fmt.Print("User Name: ", cfg.User)
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = "recordings"

	// Get a database handle.
	var err error
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	pingErr := db.Ping()
	if pingErr != nil {
		log.Fatal(pingErr)
	}
	fmt.Println("\nConnected!")
	album.SetDB(db)

	// Handle commands based on flags
	if *listArtist != "" {
		albums, err := album.AlbumsByArtist(*listArtist)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Albums found: %v\n", albums)
	} else if *getByID != 0 {
		alb, err := album.AlbumByID(*getByID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Album found: %v\n", alb)
	} else if *addTitle != "" && *addArtist != "" && *addPrice != 0 {
		albID, err := album.AddAlbum(album.Album{
			Title:  *addTitle,
			Artist: *addArtist,
			Price:  float32(*addPrice),
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID of added album: %v\n", albID)
	} else if *getAll {
		albums, err := album.GetAllAlbums()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("All Albums")
		for _, alb := range albums {
			fmt.Printf("%v\n", alb)
		}
	} else {
		fmt.Println("Please provide a valid command. Use -h for help.")
	}
}
