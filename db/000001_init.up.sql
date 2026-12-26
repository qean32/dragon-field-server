PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    name          TEXT NOT NULL,
    email         TEXT NOT NULL,
    bio           TEXT NOT NULL DEFAULT '',
    role          TEXT NOT NULL DEFAULT 'user',
    reset_token   TEXT,
    password_hash TEXT NOT NULL,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email       ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_reset_token ON users (reset_token);
CREATE INDEX        IF NOT EXISTS idx_users_role        ON users (role);

CREATE TABLE IF NOT EXISTS attributes (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL,
    formula_name TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    formula      TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_attributes_name         ON attributes (name);
CREATE UNIQUE INDEX IF NOT EXISTS idx_attributes_formula_name ON attributes (formula_name);

CREATE TABLE IF NOT EXISTS attribute_patterns (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_attribute_patterns_name ON attribute_patterns (name);

CREATE TABLE IF NOT EXISTS attributepattern_attributes (
    attribute_pattern_id INTEGER NOT NULL REFERENCES attribute_patterns (id) ON DELETE CASCADE,
    attribute_id         INTEGER NOT NULL REFERENCES attributes         (id) ON DELETE CASCADE,
    PRIMARY KEY (attribute_pattern_id, attribute_id)
);
CREATE INDEX IF NOT EXISTS idx_attributepattern_attributes_attribute_id
    ON attributepattern_attributes (attribute_id);

CREATE TABLE IF NOT EXISTS categories (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    name                 TEXT NOT NULL,
    attribute_pattern_id INTEGER REFERENCES attribute_patterns (id) ON DELETE SET NULL ON UPDATE CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name                 ON categories (name);
CREATE INDEX        IF NOT EXISTS idx_categories_attribute_pattern_id ON categories (attribute_pattern_id);

CREATE TABLE IF NOT EXISTS sub_categories (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    category_id INTEGER NOT NULL REFERENCES categories (id) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_sub_categories_category_id ON sub_categories (category_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_sub_categories_category_name ON sub_categories (category_id, name);

CREATE TABLE IF NOT EXISTS tags (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_name ON tags (name);

CREATE TABLE IF NOT EXISTS complited_attribute_patterns (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,
    attribute_pattern_id INTEGER NOT NULL REFERENCES attribute_patterns (id) ON DELETE CASCADE ON UPDATE CASCADE,
    attributes           TEXT NOT NULL DEFAULT '',
    created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_complited_attribute_patterns_attribute_pattern_id
    ON complited_attribute_patterns (attribute_pattern_id);

CREATE TABLE IF NOT EXISTS cards (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id     INTEGER NOT NULL REFERENCES categories (id)     ON DELETE RESTRICT ON UPDATE CASCADE,
    sub_category_id INTEGER NOT NULL REFERENCES sub_categories (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    author_id       INTEGER NOT NULL REFERENCES users (id)          ON DELETE RESTRICT ON UPDATE CASCADE,
    attributes      TEXT NOT NULL DEFAULT '',
    name            TEXT NOT NULL,
    subtitle        TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    label           TEXT NOT NULL DEFAULT '',
    gallery         TEXT NOT NULL DEFAULT '[]',
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_cards_category_id     ON cards (category_id);
CREATE INDEX IF NOT EXISTS idx_cards_sub_category_id ON cards (sub_category_id);
CREATE INDEX IF NOT EXISTS idx_cards_author_id       ON cards (author_id);
CREATE INDEX IF NOT EXISTS idx_cards_created_at      ON cards (created_at DESC);

CREATE TABLE IF NOT EXISTS card_tags (
    card_id INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags  (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, tag_id)
);
CREATE INDEX IF NOT EXISTS idx_card_tags_tag_id ON card_tags (tag_id);

CREATE TABLE IF NOT EXISTS card_related (
    card_id    INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    related_id INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, related_id),
    CONSTRAINT chk_card_related_not_self CHECK (card_id <> related_id)
);
CREATE INDEX IF NOT EXISTS idx_card_related_related_id ON card_related (related_id);

CREATE TABLE IF NOT EXISTS card_complited_attribute_patterns (
    card_id                        INTEGER NOT NULL REFERENCES cards                         (id) ON DELETE CASCADE,
    complited_attribute_pattern_id INTEGER NOT NULL REFERENCES complited_attribute_patterns (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, complited_attribute_pattern_id)
);
CREATE INDEX IF NOT EXISTS idx_card_complited_attribute_patterns_complited_id
    ON card_complited_attribute_patterns (complited_attribute_pattern_id);

CREATE TABLE IF NOT EXISTS comments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id  INTEGER NOT NULL REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    card_id    INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE  ON UPDATE CASCADE,
    message    TEXT NOT NULL,
    files      TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_comments_author_id  ON comments (author_id);
CREATE INDEX IF NOT EXISTS idx_comments_card_id    ON comments (card_id);
CREATE INDEX IF NOT EXISTS idx_comments_created_at ON comments (created_at DESC);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE,
    token_hash  TEXT NOT NULL,
    family      TEXT NOT NULL,
    expires_at  DATETIME NOT NULL,
    revoked_at  DATETIME,
    replaced_by TEXT NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash    ON refresh_tokens (token_hash);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_user_id       ON refresh_tokens (user_id);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_expires_at    ON refresh_tokens (expires_at);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_family_revoked ON refresh_tokens (family, revoked_at);
