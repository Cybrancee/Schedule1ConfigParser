# Schedule 1 Config Parser

# Table of Contents

- [About](#about)
- [Valid Variables](#valid-variables)
- [Issues](#issues)
- [Contributing](#contributing)

</br>

# About

A small Go tool that lets you override parts of a JSON config using environment variable. This app assumes the config file is located at `UserData/server_config.json`

</br>

# Valid Variables

| Field                     | Env Var                       | Type   |
| ------------------------- | ----------------------------- | ------ |
| maxPlayers                | MAX_PLAYERS                   | int    |
| tcpConsolePort            | TCP_CONSOLE_PORT              | int    |
| serverPort                | SERVER_PORT                   | int    |
| serverName                | SERVER_NAME                   | string |
| serverDescription         | SERVER_DESCRIPTION            | string |
| tcpConsolePassword        | TCP_CONSOLE_PASSWORD          | string |
| serverPassword            | SERVER_PASSWORD               | string |
| motdMessage               | MOTD                          | string |
| welcomeMessage            | WELCOME_MESSAGE               | string |
| saveGamePath              | SAVE_LOCATION                 | string |
| tcpConsoleEnabled         | TCP_CONSOLE_ENABLED           | bool   |
| tcpConsoleRequirePassword | TCP_CONSOLE_PASSWORD_REQUIRED | bool   |

</br>

# Building

To Build this Go app, you will need to set the correct OS and CPU Architecture. This can be done in Windows with the following commands:

```sh
set GOOS=linux
set GOARCH=amd64
```

Then you can build the app with:

```sh
go build -o config_parser main.go
```

# Issues
If you encounter any issues or have suggestions for improvement, please create a new issue.

</br>

# Contributing
We welcome contributions to this project! If you're interested in contributing, please fork the repository, make your changes, and submit a pull request.