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

## Live vehicle map

Open `/map?bus=BUS_ID` in a browser or Telegram Mini App. The map uses the
`bus_id` submitted with a GPS update; when omitted, it uses the submitted
`id` or `token`. The map refreshes the in-memory location every three seconds.

`POST /api/location` is the location ingestion endpoint. It accepts the driver's
JSON payload (`token`, `lat`, and `lon`) and legacy form submissions (`id`,
`lat`, and `lon`). Optional fields are `bus_id`, `plate_number`,
`vehicle_model`, `driver_name`, `route_name`, `lng`, `heading`, `speed_kmh`,
`status`, and `last_updated`. Optional vehicle details carry over between
updates; omitted details receive readable defaults for a new bus. Accepted
updates are authenticated by the vehicle token and published to that vehicle's
Telegram group.

`GET /api/location?bus=BUS_ID` reads the latest in-memory location for the map.
Both API responses use the `success`, `message`, and `data` envelope. Location
data includes `updated_at` (server receive time in RFC3339 format) and
`last_updated` (Unix seconds, used by the map for signal age).

Other location-related routes are `GET /` (driver page), `GET /map?bus=BUS_ID`
(live map), and `GET /healthz` (health check). Location updates are accepted
only through `POST /api/location`.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `BOT_TOKEN` | required | Telegram bot token |
| `DATABASE_URL` | unset | PostgreSQL connection URL; when set, enables the owner and vehicle API routes |
| `PORT` | `5000` | HTTP port |
| `VEHICLES_FILE` | `data/vehicles.json` | Vehicle registry path |
| `STATE_FILE` | `data/state.json` | Saved Telegram message IDs |
| `INTERVAL_SECONDS` | `10` | Minimum update interval per vehicle |
| `APP_ENV` | `development` | Logger format; use `production` for JSON logs |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |

When `DATABASE_URL` is configured, owner routes are available under `/owners`
and vehicle routes under `/vehicles`: GET/POST the collection, GET/PUT/DELETE
`/{id}`, and PATCH `/{id}/status`. Apply the SQL migrations in `migration/`
before using those endpoints. Without `DATABASE_URL`, the existing GPS and map
routes continue to run using the JSON-backed vehicle registry.

Run the test suite with:

```sh
go test ./...
```