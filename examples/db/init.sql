CREATE TABLE authors (
    id      BIGSERIAL PRIMARY KEY,
    name    TEXT NOT NULL,
    email   TEXT,
    country TEXT NOT NULL
);

CREATE TABLE posts (
    id         BIGSERIAL PRIMARY KEY,
    author_id  BIGINT NOT NULL REFERENCES authors (id),
    title      TEXT NOT NULL,
    status     TEXT NOT NULL,
    score      DOUBLE PRECISION NOT NULL,
    views      BIGINT NOT NULL,
    published  BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ,
    meta       JSONB NOT NULL DEFAULT '{}'
);

CREATE TABLE comments (
    id      BIGSERIAL PRIMARY KEY,
    post_id BIGINT NOT NULL REFERENCES posts (id),
    likes   BIGINT NOT NULL,
    body    TEXT NOT NULL
);

CREATE INDEX ON posts (author_id);
CREATE INDEX ON posts (created_at);
CREATE INDEX ON comments (post_id);

SELECT setseed(0.42);

INSERT INTO authors (name, email, country)
SELECT first || ' ' || last,
       CASE WHEN random() < 0.8 THEN lower(first || '.' || last) || '@example.com' END,
       (ARRAY['no', 'se', 'dk', 'fi', 'de', 'nl', 'fr', 'es'])[1 + floor(random() * 8)::int]
FROM (
    SELECT (ARRAY['Ada', 'Linus', 'Grace', 'Ken', 'Barbara', 'Rob', 'Margaret', 'Dennis', 'Frances', 'Bjarne',
                  'Radia', 'Guido', 'Hedy', 'Anders', 'Sophie', 'Ingrid', 'Åse', 'Søren', 'Zoë', 'José'])[1 + floor(random() * 20)::int] AS first,
           (ARRAY['Lovelace', 'Torvalds', 'Hopper', 'Thompson', 'Liskov', 'Pike', 'Hamilton', 'Ritchie', 'Allen',
                  'Stroustrup', 'Perlman', 'van Rossum', 'Lamarr', 'Hejlsberg', 'Wilson', 'Daubechies', 'Ødegård',
                  'Kierkegaard', 'Müller', 'García'])[1 + floor(random() * 20)::int] AS last
    FROM generate_series(1, 300)
) names;

INSERT INTO posts (author_id, title, status, score, views, published, created_at, deleted_at, meta)
SELECT 1 + floor(random() * 300)::int,
       title,
       status,
       round((random() * 5)::numeric, 2),
       floor(power(random(), 3) * 100000)::bigint,
       status = 'published',
       created,
       CASE WHEN random() < 0.05 THEN created + random() * interval '90 days' END,
       CASE WHEN random() < 0.85
            THEN jsonb_build_object('city', (ARRAY['Oslo', 'Bergen', 'Stockholm', 'Copenhagen', 'Helsinki', 'Berlin',
                                                    'Amsterdam', 'Paris', 'Madrid', 'Tromsø', 'Malmö', 'Zürich'])[1 + floor(random() * 12)::int])
            ELSE '{}'
       END
FROM (
    SELECT (ARRAY['Practical', 'Advanced', 'Gentle', 'Fast', 'Hidden', 'Modern', 'Idiomatic', 'Concurrent',
                  'Generic', 'Fearless', 'Typed', 'Lazy', '100%', 'Zero-cost', 'Async', 'Pragmatic'])[1 + floor(random() * 16)::int]
           || ' ' ||
           (ARRAY['Go', 'Rust', 'SQL', 'Postgres', 'Svelte', 'React', 'TypeScript', 'C++', 'Zig', 'Kotlin',
                  'WebAssembly', 'Linux', 'Kubernetes', 'Docker', 'HTTP/3', 'gRPC'])[1 + floor(random() * 16)::int]
           || ' ' ||
           (ARRAY['patterns', 'internals', 'in production', 'for beginners', 'at scale', 'tips & tricks',
                  'pitfalls', 'deep dive', 'cheat sheet', 'with snake_case', 'vs. the rest', 'in 5 minutes',
                  'from scratch', 'done right', 'Q&A', 'testing, done well', 'pipes | and filters',
                  '— a love letter', 'på norsk', 'wow!'])[1 + floor(random() * 20)::int] AS title,
           (ARRAY['draft', 'published', 'published', 'published', 'archived'])[1 + floor(random() * 5)::int] AS status,
           now() - random() * interval '730 days' AS created
    FROM generate_series(1, 20000)
) generated;

INSERT INTO comments (post_id, likes, body)
SELECT 1 + floor(random() * 20000)::int,
       floor(power(random(), 2) * 500)::bigint,
       (ARRAY['Great read!', 'This saved my day', 'I disagree with the second point', 'Typo in the title',
              'Can you share the code?', 'Bookmarked', 'What about generics?', 'Tusen takk!',
              'Works on my machine', '50% of this is wrong', 'TL;DR?', 'More please'])[1 + floor(random() * 12)::int]
FROM generate_series(1, 80000);

ANALYZE;
