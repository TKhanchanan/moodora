# Moodora API

Go backend for Moodora.

## Moon Phase — NASA SVS Dial-A-Moon

The `/api/v1/moon/by-date` endpoint uses NASA SVS Dial-A-Moon as the primary moon image provider. Credentials stay in the API process and are never sent to the frontend.

Configure:

```env
MOON_PROVIDER=nasa_svs
NASA_SVS_BASE_URL=https://svs.gsfc.nasa.gov/api
NASA_SVS_TIMEOUT_SECONDS=10
MOON_CACHE_TTL_SECONDS=86400
```

Legacy AstronomyAPI provider (fallback):

```env
MOON_PROVIDER=astronomyapi
ASTRONOMY_API_APP_ID=
ASTRONOMY_API_APP_SECRET=
ASTRONOMY_API_BASE_URL=https://api.astronomyapi.com
ASTRONOMY_API_TIMEOUT_SECONDS=10
```

Test locally:

```sh
curl "http://localhost:8080/api/v1/moon/by-date?date=2026-06-18&timezone=Asia/Bangkok"
```

The response combines NASA SVS moon image, phase data, illumination, moon age, distance, diameter, Thai phase labels, and Thai self-reflection interpretation. If NASA SVS fails, the endpoint falls back to internal calculation with an empty `imageUrl` and `source.fallbackUsed=true`.

Responses are cached in Redis by provider, timezone, and date:

```text
moon:by-date:nasa_svs:Asia/Bangkok:2026-06-18
```

The cache TTL is controlled by `MOON_CACHE_TTL_SECONDS`.
