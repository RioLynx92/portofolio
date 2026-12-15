-- Migration 00001: the Portfolio tab's tables.
--
-- How goose reads this file:
--   * The "Up" section below runs on `goose up`     (make the change).
--   * The "Down" section below runs on `goose down` (undo it).
--   * Those two section markers are special comments that goose reads.
--     Gotcha: goose treats ANY comment line containing the plus sign
--     followed by the word goose as one of its markers, so never write
--     that combination in your own comments (it fails to parse).
--   * The number in the file name (00001) is the order. Once a migration is
--     applied (and pushed), never edit it: write a new migration instead.
--
-- SQL reminders:
--   * `--` starts a comment (like `//` in JS).
--   * Every statement ends with `;`.
--   * Keywords (CREATE, TABLE, ...) are written in CAPS by convention only;
--     SQL doesn't care about upper/lower case for keywords.

-- +goose Up

-- ---------------------------------------------------------------------------
-- projects: one row per project shown on the Portfolio tab.
-- ---------------------------------------------------------------------------
CREATE TABLE projects (
    -- The row's unique number, assigned by Postgres: 1, 2, 3, ...
    --   bigint            = a big whole number (64-bit), so we never run out.
    --   GENERATED ALWAYS AS IDENTITY = Postgres picks the number; we can't
    --                       set it by hand. (Modern replacement for "serial".)
    --   PRIMARY KEY       = the column that identifies a row: unique, never empty.
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Readable URL part: /projects/portfolio-site
    --   text     = a string of any length (Postgres has no reason to limit it).
    --   NOT NULL = required. Without it, a column may be NULL ("no value").
    --   UNIQUE   = two projects can't have the same slug.
    --   CHECK    = a rule every row must pass. `~` means "matches this regex":
    --              lowercase letters/digits, separated by single hyphens.
    slug            text NOT NULL UNIQUE
                    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),

    title           text NOT NULL,
    summary         text NOT NULL,          -- one line for the project card

    -- Long text for the detail page. DEFAULT '' = if we don't give a value,
    -- store an empty string. So it's never NULL, but a draft can leave it blank.
    description     text NOT NULL DEFAULT '',

    -- Optional fields: no NOT NULL, so NULL means "not filled in".
    client          text,                   -- company/client; NULL = personal project
    role            text,                   -- e.g. 'Frontend Developer'

    -- A list of strings in one column (a Postgres array): {Go,PostgreSQL,Next.js}
    -- DEFAULT '{}' = an empty list (that's how Postgres writes an empty array).
    tech_stack      text[] NOT NULL DEFAULT '{}',

    -- The period. `date` = a day without a time (2024-01-31).
    -- ended_on NULL = still ongoing.
    started_on      date,
    ended_on        date,

    repo_url        text,                   -- optional links, fill in later
    live_url        text,

    featured        boolean NOT NULL DEFAULT false,  -- show on the home page?
    sort_order      integer NOT NULL DEFAULT 0,      -- you choose the order

    -- timestamptz = date + time + timezone ("timestamp with time zone").
    -- Always prefer it over plain `timestamp`, which forgets the timezone.
    -- NULL = draft (only visible in the admin).
    published_at    timestamptz,

    -- now() = the current time when the row is inserted.
    -- updated_at is NOT changed automatically on UPDATE: our Go queries
    -- will set `updated_at = now()` themselves.
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),

    -- A rule that involves two columns, so it's written after them.
    -- It has a name so the error message is readable if it's ever broken.
    CONSTRAINT projects_period_valid
        CHECK (ended_on IS NULL OR started_on IS NULL OR ended_on >= started_on)
);

-- ---------------------------------------------------------------------------
-- project_images: the gallery. One project has MANY images
-- (a "one-to-many" relationship).
-- ---------------------------------------------------------------------------
CREATE TABLE project_images (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- The link to the project this image belongs to. This is a FOREIGN KEY:
    --   REFERENCES projects (id) = the value must be an existing projects.id.
    --                              Postgres refuses an image for project 999
    --                              if project 999 doesn't exist.
    --   ON DELETE CASCADE        = when a project is deleted, delete its
    --                              images too (no orphan images left behind).
    project_id      bigint NOT NULL
                    REFERENCES projects (id) ON DELETE CASCADE,

    -- Where the image lives. For now just a URL/path as text;
    -- real uploads come with the admin step.
    url             text NOT NULL,

    alt_text        text NOT NULL DEFAULT '',  -- for screen readers
    caption         text,                      -- e.g. 'Dashboard, data blurred'
    sort_order      integer NOT NULL DEFAULT 0, -- lowest = the cover image

    created_at      timestamptz NOT NULL DEFAULT now()
);

-- An INDEX is like the index at the back of a book: it lets Postgres find
-- "all images of project 10" without reading every row of the table.
-- Postgres indexes PRIMARY KEY and UNIQUE columns automatically, but NOT
-- foreign keys, so we add this one ourselves. We'll query images by
-- project_id all the time.
CREATE INDEX project_images_project_id_idx ON project_images (project_id);


-- +goose Down

-- Undo in the REVERSE order: project_images points to projects, so it must
-- go first. (Postgres won't drop projects while another table depends on it.)
-- Dropping a table also drops its indexes.
DROP TABLE project_images;
DROP TABLE projects;
