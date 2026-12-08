-- Schema for the WhoKnows database.
-- Compatible with the legacy pages table, so a legacy whoknows.db can be reused.
-- Only CREATE ... IF NOT EXISTS: applying the schema never deletes data.

CREATE TABLE IF NOT EXISTS pages (
    title TEXT PRIMARY KEY UNIQUE,
    url TEXT NOT NULL UNIQUE,
    language TEXT NOT NULL CHECK(language IN ('en', 'da')) DEFAULT 'en',
    last_updated TIMESTAMP,
    content TEXT NOT NULL
);

-- Users. Passwords are stored as bcrypt hashes (the legacy app used unsalted MD5).
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL
);
