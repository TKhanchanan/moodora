# Moodora API

Go backend for Moodora.

## AstronomyAPI Moon Phase

The `/api/v1/moon/by-date` endpoint can use AstronomyAPI Studio Moon Phase for generated PNG moon images. Credentials stay in the API process and are never sent to the frontend.

Configure:

```env
ASTRONOMY_API_APP_ID=
ASTRONOMY_API_APP_SECRET=
ASTRONOMY_API_BASE_URL=https://api.astronomyapi.com
ASTRONOMY_API_TIMEOUT_SECONDS=10
MOON_PROVIDER=astronomyapi
MOON_CACHE_TTL_SECONDS=86400
```

Test locally:

```sh
curl "http://localhost:8080/api/v1/moon/by-date?date=2026-05-13&timezone=Asia/Bangkok"
```

The response combines `imageUrl` from AstronomyAPI with Moodora's internal deterministic moon phase, illumination, moon age, Thai phase labels, and Thai self-reflection interpretation. If AstronomyAPI fails or credentials are missing, the endpoint returns the internal calculation with an empty `imageUrl` and `source.fallbackUsed=true`.

Responses are cached in Redis by provider, timezone, and date:

```text
moon:by-date:astronomyapi:Asia/Bangkok:2026-05-13
```

The cache TTL is controlled by `MOON_CACHE_TTL_SECONDS`.
