CREATE TABLE combos (
    id                INTEGER PRIMARY KEY,
    user_id           INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    first_perfume_id  INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    second_perfume_id INTEGER NOT NULL REFERENCES perfumes(id) ON DELETE CASCADE,
    rating            INTEGER CHECK (rating BETWEEN 1 AND 5),
    note              TEXT NOT NULL DEFAULT '',
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL,
    CHECK (first_perfume_id <> second_perfume_id)
);

CREATE UNIQUE INDEX combos_unique_pair ON combos(
    user_id,
    min(first_perfume_id, second_perfume_id),
    max(first_perfume_id, second_perfume_id)
);

CREATE TABLE combo_tags (
    combo_id INTEGER NOT NULL REFERENCES combos(id) ON DELETE CASCADE,
    kind     TEXT NOT NULL CHECK (kind IN ('occasion', 'season')),
    value    TEXT NOT NULL
);

CREATE INDEX combos_user_id ON combos(user_id);
CREATE INDEX combos_first_perfume_id ON combos(first_perfume_id);
CREATE INDEX combos_second_perfume_id ON combos(second_perfume_id);
CREATE INDEX combo_tags_combo_id ON combo_tags(combo_id);
