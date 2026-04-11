-- scheduler table
CREATE TABLE scheduler (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    CHAR(8) NOT NULL DEFAULT "",
    title   VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT,
    repeat  VARCHAR(128)

);
-- index on date column
CREATE INDEX ind_date on scheduler(date);
