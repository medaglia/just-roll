# just-roll

A Discord bot that does one thing: **roll dice**.

No database. No tracking. No accounts. Just dice.

## Features

- Discord slash command `/roll` with standard [dice notation](https://en.wikipedia.org/wiki/Dice_notation)
- Powered by [justinian/dice](https://github.com/justinian/dice) for expression parsing
- Defaults to `1d100` if no expression is provided

## Usage

```text
/roll [expression]
```

| Example | Result |
| --- | --- |
| `/roll` | Rolls `1d100` |
| `/roll 2d6` | Rolls 2 six-sided dice |
| `/roll 4d6+3` | Rolls 4d6 and adds 3 |
| `/roll 2d20kh1` | Rolls 2d20, keeps highest (advantage) |

## Running

Set the following environment variables, then run the binary:

```sh
export BOT_TOKEN="your-discord-bot-token"
export GUILD_ID="your-guild-id"        # optional; omit to register commands globally
export REMOVE_COMMANDS="false"         # optional; set to "false" to keep commands after shutdown

go run main.go
```

## Building

```sh
go build -o just-roll .
```

## Dependencies

- [bwmarrin/discordgo](https://github.com/bwmarrin/discordgo)
- [justinian/dice](https://github.com/justinian/dice)
