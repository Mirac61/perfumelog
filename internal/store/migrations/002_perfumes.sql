CREATE TABLE perfumes (
    id                 INTEGER PRIMARY KEY,
    user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name               TEXT NOT NULL,
    brand              TEXT NOT NULL,
    concentration      TEXT NOT NULL DEFAULT '' CHECK (concentration IN ('', 'edt', 'edp', 'parfum', 'edc', 'extrait', 'other')),
    release_year       INTEGER NOT NULL DEFAULT 0,
    bottle_kind        TEXT NOT NULL DEFAULT 'bottle' CHECK (bottle_kind IN ('bottle', 'sample', 'decant')),
    size_ml            INTEGER NOT NULL DEFAULT 0,
    fill_level         TEXT NOT NULL DEFAULT 'full' CHECK (fill_level IN ('full', 'half', 'low', 'empty')),
    listed_sillage     INTEGER CHECK (listed_sillage BETWEEN 1 AND 5),
    own_sillage        INTEGER CHECK (own_sillage BETWEEN 1 AND 5),
    listed_longevity   INTEGER CHECK (listed_longevity BETWEEN 1 AND 5),
    own_longevity      INTEGER CHECK (own_longevity BETWEEN 1 AND 5),
    liking             INTEGER CHECK (liking BETWEEN 1 AND 5),
    personal_note      TEXT NOT NULL DEFAULT '',
    reference_url      TEXT NOT NULL DEFAULT '',
    source             TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'fragella', 'scento')),
    source_reference   TEXT NOT NULL DEFAULT '',
    source_fetched_at  TEXT NOT NULL DEFAULT '',
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL
);

CREATE TABLE perfume_notes (
    perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    layer      TEXT NOT NULL CHECK (layer IN ('top', 'heart', 'base', 'unsorted')),
    position   INTEGER NOT NULL,
    name       TEXT NOT NULL
);

CREATE TABLE perfume_tags (
    perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('direction', 'season', 'daytime', 'occasion')),
    value      TEXT NOT NULL
);

CREATE TABLE photos (
    id         INTEGER PRIMARY KEY,
    perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    file_name  TEXT NOT NULL,
    origin     TEXT NOT NULL CHECK (origin IN ('own', 'source')),
    position   INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL
);

CREATE INDEX perfumes_user_id ON perfumes(user_id);
CREATE INDEX perfume_notes_perfume_id ON perfume_notes(perfume_id);
CREATE INDEX perfume_tags_perfume_id ON perfume_tags(perfume_id);
CREATE INDEX photos_perfume_id ON photos(perfume_id);
