package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"

	"github.com/BurntSushi/toml"
)

// Console Colours
const (
	ColReset = "\033[0m"
	ColRed   = "\033[31m"
	ColGreen = "\033[32m"
)

// Defines variables to edit in config file from enviroment vars
type Config struct {
	MaxPlayers         int    `toml:"server.maxPlayers" env:"MAX_PLAYERS"`
	TCPConsolePort     int    `toml:"tcpConsole.tcpConsolePort" env:"TCP_CONSOLE_PORT"`
	ServerPort         int    `toml:"server.serverPort" env:"SERVER_PORT"`
	ServerName         string `toml:"server.serverName" env:"SERVER_NAME"`
	ServerDescription  string `toml:"server.serverDescription" env:"SERVER_DESCRIPTION"`
	TCPConsolePassword string `toml:"tcpConsole.tcpConsolePassword" env:"TCP_CONSOLE_PASSWORD"`
	ServerPassword     string `toml:"server.serverPassword" env:"SERVER_PASSWORD"`
	// MOTD                       string `toml:"motdMessage" env:"MOTD"` // seems to be depricated
	// WelcomeMessage             string `toml:"welcomeMessage" env:"WELCOME_MESSAGE"`
	SaveFileLocation           string `toml:"storage.saveGamePath" env:"SAVE_LOCATION"`
	TCPConsoleEnabled          bool   `toml:"tcpConsole.tcpConsoleEnabled" env:"TCP_CONSOLE_ENABLED"`
	TCPConsolePasswordRequired bool   `toml:"tcpConsole.tcpConsoleRequirePassword" env:"TCP_CONSOLE_PASSWORD_REQUIRED"`
}

func main() {
	filePath := "UserData/server_config.toml"

	// Read config file
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("%sError: Could not read %s%s\n", ColRed, filePath, ColReset)
		return
	}

	// Convert the file into a map
	var fullMap map[string]interface{}
	if _, err := toml.Decode(string(data), &fullMap); err != nil {
		fmt.Printf("%sError parsing TOML: %v%s\n", ColRed, err, ColReset)
		return
	}

	// Extract variables we want to edit
	var config Config
	if _, err := toml.Decode(string(data), &config); err != nil {
		fmt.Printf("%sError extracting config: %v%s\n", ColRed, err, ColReset)
		return
	}

	// Update the struct from Environment Variables
	updateFromEnv(&config)

	// Convert the updated struct back to map entries
	v := reflect.ValueOf(config)
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		tag := t.Field(i).Tag.Get("toml")
		if tag != "" {
			updateNestedMap(fullMap, tag, v.Field(i).Interface())
		}
	}

	// Save the map as the config file
	f, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("%sError writing file: %v%s\n", ColRed, err, ColReset)
		return
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	err = encoder.Encode(fullMap)
	if err != nil {
		fmt.Printf("%sError encoding TOML: %v%s\n", ColRed, err, ColReset)
		return
	}

	fmt.Printf("%sConfig update complete %s\n", ColGreen, ColReset)
}

// Helper to handle the nested TOML sections
func updateNestedMap(m map[string]interface{}, path string, value interface{}) {

	// Look for a dot in the tag name
	for i := 0; i < len(path); i++ {

		// If theres a dot spit into section key
		if path[i] == '.' {

			// Split at start to i
			section := path[:i]

			// Split after I to end
			key := path[i+1:]

			// If the section exists update the value inside it
			if subMap, ok := m[section].(map[string]interface{}); ok {
				subMap[key] = value
				return
			}
		}
	}
	// If no dot its a top-level key
	m[path] = value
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
