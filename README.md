# staryes-stats

Small Gin service that exposes the StarYes point-of-sale statistics in the same format as `eplay-stats`.

## Usage

```
GET /api?startdate=YYYY-MM-DD&enddate=YYYY-MM-DD
```

Returns `{"data": [...]}` with one row per point of sale per day. Requests are only accepted from the whitelisted IPs in `middleware/ipfilter.go`.

The StarYes endpoint (`POST https://www.staryes.it/webanagrafica/services/getstatistichepvr.jsp`) only accepts one day per request, so a date range is fetched one day at a time (5 requests in parallel) and merged in date order. If any day fails, the whole request returns 502.

## Configuration

Copy `.env.sample` to `.env`:

| Variable | Description |
|---|---|
| `STARYES_USER` | `user` sent to the StarYes API (required) |
| `ID_PV` | `id_pv` sent to the StarYes API, `0` means all the points of sale (optional, defaults to `0`) |
| `PORT` | Port the server listens on |

## Running

```
make build   # build the binary
make run     # build and run in the foreground
make start   # run in the background, logging to output.log
make stop    # stop the background process
make logs    # tail output.log
```

## Field mapping

StarYes returns every value as a string, with the amounts in cents.

| Output field | StarYes source | Notes |
|---|---|---|
| `id` | `cod_punto` | |
| `campaign` | `cod_punto` | |
| `date` | `data` | Converted from `YYYYMMDD` to `YYYY-MM-DD` |
| `signups` | `conti_creati` | Accounts created, not `conti_validati` |
| `ftd` | `primo_deposito` | |
| `deposits` | `imp_depositi` / 100 | Deposited amount in euros |
| `depo` | `depositi` | Number of deposits |
| `bet` | `bet_sport` + `bet_casino` | Cents |
| `win` | `won_sport` + `won_casino` | Cents |
| `bonus` | `bet_bonus_sport` + `bet_bonus_casino` | Cents |
| `ggr` | `bet` − `win` | Cents, computed |
| `withd` | `imp_prelievi_processati` | Withdrawn amount in cents |
| `netrev` | `ggr` − `bonus` | Cents, computed (StarYes has no net revenue field) |
| `cpa` | — | Always 0, not provided |
| `clicks` | — | Always 0, not provided |
| `cpaCommission` | — | Always 0, not provided |
| `revShareCommission` | — | Always 0, not provided |
| `totalCommission` | — | Always 0, not provided |

Unused StarYes fields: `id_conto_padre`, `conti_validati`, `prelievi_processati`.
