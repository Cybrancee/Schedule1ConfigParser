package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
)

// Console Colours
const (
	ColReset = "\033[0m"
	ColRed   = "\033[31m"
	ColGreen = "\033[32m"
)

// Defines variables to edit in config file from enviroment vars
type Config struct {
	MaxPlayers                 int    `json:"maxPlayers" env:"MAX_PLAYERS"`
	TCPConsolePort             int    `json:"tcpConsolePort" env:"TCP_CONSOLE_PORT"`
	ServerPort                 int    `json:"serverPort" env:"SERVER_PORT"`
	ServerName                 string `json:"serverName" env:"SERVER_NAME"`
	ServerDescription          string `json:"serverDescription" env:"SERVER_DESCRIPTION"`
	TCPConsolePassword         string `json:"tcpConsolePassword" env:"TCP_CONSOLE_PASSWORD"`
	ServerPassword             string `json:"serverPassword" env:"SERVER_PASSWORD"`
	MOTD                       string `json:"motdMessage" env:"MOTD"`
	WelcomeMessage             string `json:"welcomeMessage" env:"WELCOME_MESSAGE"`
	SaveFileLocation           string `json:"saveGamePath" env:"SAVE_LOCATION"`
	TCPConsoleEnabled          bool   `json:"tcpConsoleEnabled" env:"TCP_CONSOLE_ENABLED"`
	TCPConsolePasswordRequired bool   `json:"tcpConsoleRequirePassword" env:"TCP_CONSOLE_PASSWORD_REQUIRED"`
}

func main() {
	filePath := "UserData/server_config.json"

	// Read config file
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("%sError: Could not read %s%s\n", ColRed, filePath, ColReset)
		return
	}

	// Convert the file into a map
	var fullMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &fullMap); err != nil {
		fmt.Printf("%sError parsing JSON: %v%s\n", ColRed, err, ColReset)
		return
	}

	// Extract variables we want to edit
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Printf("%sError extracting config: %v%s\n", ColRed, err, ColReset)
		return
	}

	// Update the struct from Environment Variables
	updateFromEnv(&config)

	// Convert the updated struct back to map entries
	updatedConfigBytes, _ := json.Marshal(config)
	var updatedMap map[string]json.RawMessage
	json.Unmarshal(updatedConfigBytes, &updatedMap)

	for k, v := range updatedMap {
		fullMap[k] = v
	}

	// Save the map as the config file
	finalData, _ := json.MarshalIndent(fullMap, "", "    ")
	err = os.WriteFile(filePath, finalData, 0644)
	if err != nil {
		fmt.Printf("%sError writing file: %v%s\n", ColRed, err, ColReset)
		return
	}

	fmt.Printf("%sConfig update complete %s\n", ColGreen, ColReset)
}

func updateFromEnv(cfg *Config) {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	// Loop through every field
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		envTag := t.Field(i).Tag.Get("env")

		// If environment variable exists and isnt empty
		if val, exists := os.LookupEnv(envTag); exists && val != "" {

			// switch case to decide how to format variable
			switch field.Kind() {

			case reflect.String:
				field.SetString(val)

			case reflect.Int:

				// convert to int
				if iVal, err := strconv.Atoi(val); err == nil {
					field.SetInt(int64(iVal))
				}

			case reflect.Bool:

				// convert 1/0 to true/false
				if val == "1" {
					field.SetBool(true)
				} else if val == "0" {
					field.SetBool(false)
				}
			}
		}
	}
}
