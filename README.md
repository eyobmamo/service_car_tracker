# Shuttle Employ

Small HTTP service that receives a driver's GPS position and publishes one live location per vehicle to a Telegram group.

## First run

1. Create a Telegram bot with `@BotFather` and copy its token.
2. Add the bot to the Telegram group for the vehicle. The bot needs permission to send and edit messages.
3. Copy the example registry:

   ```sh        
   mkdir -p data
   cp data/vehicles.example.json data/vehicles.json
   ```

4. Edit `data/vehicles.json`:

   - `token`: a private token used by that vehicle's phone.
   - `name`: a readable vehicle name.
   - `chat_id`: the Telegram group chat ID, commonly a negative number for groups.

5. Copy `.env.example` to `.env` and set `BOT_TOKEN`. Values exported in the process environment take precedence over values in `.env`.

6. Start the server:

   ```sh        
   go run .
   ```

   The server listens on `http://localhost:5000`.

7. Open `http://localhost:5000` on the driver's phone, enter the vehicle token, and select **Start trip**. The browser will ask for location permission.

Check that the server is alive with:

```sh
curl http://localhost:5000/healthz
```

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `BOT_TOKEN` | required | Telegram bot token |
| `PORT` | `5000` | HTTP port |
| `VEHICLES_FILE` | `data/vehicles.json` | Vehicle registry path |
| `STATE_FILE` | `data/state.json` | Saved Telegram message IDs |
| `INTERVAL_SECONDS` | `10` | Minimum update interval per vehicle |
| `APP_ENV` | `development` | Logger format; use `production` for JSON logs |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

Run the test suite with:

```sh
go test ./...
```