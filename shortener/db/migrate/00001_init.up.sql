CREATE TABLE IF NOT EXISTS url_mappings (
    id   SERIAL PRIMARY KEY,
    url varchar UNIQUE NOT NULL,
    shortUrl varchar UNIQUE NOT NULL
);