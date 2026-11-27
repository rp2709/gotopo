DROP TABLE IF EXISTS paths;
CREATE TABLE paths(
  pid SERIAL PRIMARY KEY
);

DROP TABLE IF EXISTS paths_edges CASCADE;
CREATE TABLE paths_edges(
  pid INTEGER REFERENCES paths(pid),
  eid INTEGER REFERENCES edges(eid),
    PRIMARY KEY(pid,eid),
  seq INTEGER NOT NULL
);

DROP VIEW IF EXISTS paths_joined;
CREATE VIEW paths_joined AS
SELECT
    p.pid,
    e.*
FROM paths p
INNER JOIN paths_edges pe on p.pid = pe.pid
INNER JOIN edge_agg e ON pe.eid = e.edge_id
ORDER BY pe.seq;

