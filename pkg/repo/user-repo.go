package repo

import "com.lanns.simple/pkg/database"

func something() {
	err := database.InitDB("sqlite:///simple.db")
	if err != nil {
		panic(err)
	}
}
