CREATE DATABASE IF NOT EXISTS web
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

CREATE USER IF NOT EXISTS 'devloper'@'%' IDENTIFIED BY 'devloper123';

GRANT ALL PRIVILEGES ON web.* TO 'devloper'@'%';

FLUSH PRIVILEGES;

USE web;

DROP TABLE IF EXISTS email_verifications;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
  id            CHAR(32)      NOT NULL PRIMARY KEY,
  name          VARCHAR(255)  NOT NULL,
  email         VARCHAR(255)  NOT NULL UNIQUE,
  password_hash TEXT          NOT NULL,
  status        VARCHAR(32)   NOT NULL,
  created_at    TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
                               ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci;

CREATE TABLE email_verifications (
  id         CHAR(32)      NOT NULL PRIMARY KEY,
  user_id    CHAR(32)      NOT NULL,
  email      VARCHAR(255)  NOT NULL,
  token      VARCHAR(64)   NOT NULL UNIQUE,
  expires_at DATETIME(6)   NOT NULL,
  used_at    DATETIME(6)   NULL,
  created_at TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
                           ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_email_verifications_user_id
    FOREIGN KEY (user_id) REFERENCES users(id)
      ON DELETE CASCADE
      ON UPDATE CASCADE
) ENGINE=InnoDB
  DEFAULT CHARSET = utf8mb4
  COLLATE = utf8mb4_unicode_ci;
