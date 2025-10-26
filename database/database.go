package database

var connection string

func init () { // init akan selalu dijalankan dulu ketika package digunakan
	connection = "MySQL"
}

func GetDatabase () string {
	return connection
}