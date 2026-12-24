CREATE TABLE articles (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    url text NOT NULL,
    status text NOT NULL DEFAULT 'processing',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX articles_user_created_idx ON articles (user_id, created_at DESC, id DESC);
CREATE TABLE article_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    article_id bigint NOT NULL UNIQUE REFERENCES articles(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending',
    created_at timestamptz NOT NULL DEFAULT now()
);
