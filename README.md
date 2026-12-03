# Transcripto AI

[![CI](https://github.com/usamashoukatcs/transcripto-ai/actions/workflows/ci.yml/badge.svg)](https://github.com/usamashoukatcs/transcripto-ai/actions/workflows/ci.yml)

A REST API in Go for speech-to-text with automatic summaries (AssemblyAI) and text-to-speech (Google Cloud), with JWT-based user accounts.

## Features

- **Accounts:** sign up and log in. Passwords are hashed with bcrypt, and a JWT is issued in an HttpOnly cookie.
- **Transcription:** an audio file is uploaded to AssemblyAI. The API waits for the result and saves the transcript and a bullet-point summary for the user.
- **Transcripts:** list your own transcripts, fetch one, or delete one.
- **Text-to-speech:** converts text to an MP3 file with Google Cloud Text-to-Speech, with a choice of language code and voice gender.

## Tech stack

Go · Gin · GORM + MySQL · golang-jwt v5 · bcrypt · AssemblyAI API · Google Cloud Text-to-Speech

## Structure

```
main.go         startup: env check, DB migration, routes
config/         MySQL connection
routes/         route definitions
controllers/    request handlers (users, transcripts, text-to-speech)
middleware/     JWT cookie authentication
helpers/        token creation and validation
services/       AssemblyAI and Google TTS clients
models/         GORM models and API types
```

## API

| Method | Path | Auth |
|---|---|---|
| POST | `/users/signup` | – |
| POST | `/users/login` | – |
| POST | `/transcript` (`{"audio_url": "<file in UPLOAD_DIR>"}`) | cookie |
| GET | `/transcripts` | cookie |
| GET / DELETE | `/transcript/:transcript_id` | cookie, owner only |
| POST | `/text-to-speech` (`{"text", "language_code", "gender"}`) | cookie |

## Setup

1. Create a MySQL database, an AssemblyAI API key and a Google Cloud service account with Text-to-Speech enabled.
2. Run `cp .env.example .env` and fill in the values. `SECRET_KEY` must be at least 32 random characters (`openssl rand -hex 32`).
3. Put audio files in `uploads/`.
4. Start the server with `go run .`. It listens on `PORT` (default 5000), and tables are created automatically.

For local development over plain http, set `COOKIE_SECURE=false`.

## Security

- Passwords are hashed with bcrypt (cost 14) and never returned by the API. Login responses contain only profile fields.
- JWTs are signed with HS256, and validation accepts only HS256 and requires an expiry. The server refuses to start unless `SECRET_KEY` is at least 32 characters.
- The session cookie is `HttpOnly`, `SameSite=Strict`, and `Secure` by default.
- Every transcript route requires a valid token, and reading or deleting a transcript is only allowed for its owner (other users get 404).
- New accounts always get the `USER` role. Signup only copies name, email, phone and password from the request, so the role, IDs and transcripts can't be set by the client.
- Login returns the same error for an unknown email and a wrong password, so it doesn't reveal which emails are registered.
- Input validation: required fields, email format and password length on signup. Audio paths are restricted to `UPLOAD_DIR`, which blocks absolute paths and `../`. TTS text is limited to 5000 bytes.
- Error responses don't include internal error details; those are only logged on the server.
- CI runs `go vet`, the tests, `govulncheck` and `gosec` on every push and pull request.

## Tests

`go test ./...` runs HTTP tests against the real router with an in-memory SQLite database (no MySQL or API keys needed). They check that:

- requests with no token, a forged, unsigned, expired or edited token are rejected with 401
- one user can't read, delete or list another user's transcript (404)
- signup ignores `user_type`, `user_id`, `ID` and `transcripts` sent by the client
- audio paths with `../` or an absolute path are rejected (400)

## Limitations and future work

- Audio is read from a server folder, not uploaded through the API. A multipart upload endpoint would be the next step.
- There is no refresh endpoint yet. The refresh token is created but not used, and both tokens are stored in the database in plain text.
- No rate limiting on login or on the paid AI endpoints.
- The generated MP3 is saved on the server and its file name is returned, but there's no download endpoint.

## Credits

The user and JWT helper structure (`SignedDetails`, `GenerateToken`, `UpdateAllTokens`) follows a widely used Gin + JWT tutorial pattern. It was extended with transcription, summaries, text-to-speech and the security fixes listed above.
