# Security Guide

- **Authentication**: Stateless HS256 JWT tokens with 24h expiration. Always set a strong `JWT_SECRET` in `.env` for production deployments.
- **Password Storage**: Passwords are hashed using salted iterated HMAC-SHA256 (`10,000` iterations) and verified in constant time (`crypto/subtle`).
- **CORS**: Configured via `CORS_ALLOWED_ORIGIN` middleware.
- **No Arbitrary Host Execution**: Container operations use explicit, parameterized `docker` subcommands (`start`, `stop`, `restart`, `logs`, `ps`, `images`) rather than shell interpolation.
- **Default Credentials**: Change the seeded `admin@deploydock.local` (`admin123`) password immediately after first login in production.
