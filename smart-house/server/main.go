package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type SensorData struct {
	Temp     float64 `json:"temp"`
	Humidity float64 `json:"humidity"`
	Pressure float64 `json:"pressure"`
	Current  float64 `json:"current"`
	Voltage  float64 `json:"voltage"`
	Power    float64 `json:"power"`
	Time     string  `json:"time"`
}

type Command struct {
	LED int `json:"led"`
	Fan int `json:"fan"`
}

var db *sql.DB
var currentCommand Command

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./smart_house.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTable()
	go runRules()

	http.HandleFunc("/api/sensors", handleSensors)
	http.HandleFunc("/api/commands", handleCommands)
	http.HandleFunc("/api/data", getData)
	http.HandleFunc("/api/rules", handleRules)

	log.Println("Сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS sensors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		temp REAL,
		humidity REAL,
		pressure REAL,
		current REAL,
		voltage REAL,
		power REAL,
		time TEXT
	)`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func handleSensors(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	temp, _ := strconv.ParseFloat(r.FormValue("temp"), 64)
	humidity, _ := strconv.ParseFloat(r.FormValue("humidity"), 64)
	pressure, _ := strconv.ParseFloat(r.FormValue("pressure"), 64)
	current, _ := strconv.ParseFloat(r.FormValue("current"), 64)
	voltage, _ := strconv.ParseFloat(r.FormValue("voltage"), 64)
	power, _ := strconv.ParseFloat(r.FormValue("power"), 64)

	log.Printf("Получены данные: temp=%.1f, humidity=%.1f, pressure=%.1f, current=%.2f, voltage=%.2f, power=%.2f",
		temp, humidity, pressure, current, voltage, power)

	_, err := db.Exec("INSERT INTO sensors (temp, humidity, pressure, current, voltage, power, time) VALUES (?, ?, ?, ?, ?, ?, ?)",
		temp, humidity, pressure, current, voltage, power, time.Now().Format(time.RFC3339))
	if err != nil {
		log.Println("Ошибка сохранения:", err)
	} else {
		log.Println("Данные сохранены в БД")
	}

	processSensorData(temp, humidity, pressure, current, voltage, power)

	db.Exec("DELETE FROM sensors WHERE time < datetime('now', '-30 days')")

	w.WriteHeader(http.StatusOK)
}

func handleCommands(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		log.Printf("Отправка команд ESP32: led=%d, fan=%d", currentCommand.LED, currentCommand.Fan)
		json.NewEncoder(w).Encode(currentCommand)
	} else if r.Method == "POST" {
		var cmd Command
		json.NewDecoder(r.Body).Decode(&cmd)
		currentCommand = cmd
		log.Printf("Получена команда от веб-интерфейса: led=%d, fan=%d", cmd.LED, cmd.Fan)
		w.WriteHeader(http.StatusOK)
	}
}

func getData(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT temp, humidity, pressure, current, voltage, power, time FROM sensors ORDER BY time DESC LIMIT 100")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var data []SensorData
	for rows.Next() {
		var s SensorData
		rows.Scan(&s.Temp, &s.Humidity, &s.Pressure, &s.Current, &s.Voltage, &s.Power, &s.Time)
		data = append(data, s)
	}

	json.NewEncoder(w).Encode(data)
}

func handleRules(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Правила работают"))
}

func processSensorData(temp, humidity, pressure, current, voltage, power float64) {
	if temp > 25.0 {
		currentCommand.Fan = 4095
		log.Printf("Правило: температура %.1f > 25°C, включаю вентилятор", temp)
	} else {
		currentCommand.Fan = 0
		log.Printf("Правило: температура %.1f <= 25°C, выключаю вентилятор", temp)
	}
}

func runRules() {
	for {
		time.Sleep(60 * time.Second)
		log.Println("Проверка правил автоматизации")
	}
}
