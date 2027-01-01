CREATE TABLE IF NOT EXISTS chats (
  id BIGSERIAL NOT NULL PRIMARY KEY,
  low_user_id BIGINT NOT NULL,
  low_user_id_deleted BOOLEAN NOT NULL,
  high_user_id BIGINT NOT NULL,
  high_user_id_deleted BOOLEAN NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,

  CONSTRAINT fk_low_user_id FOREIGN KEY (low_user_id) REFERENCES users (id) ON DELETE NO ACTION,
  CONSTRAINT fk_high_user_id FOREIGN KEY (high_user_id) REFERENCES users (id) ON DELETE NO ACTION,
  CONSTRAINT chk_higher_user_id CHECK(high_user_id > low_user_id),
  CONSTRAINT chk_user_id_not_equal CHECK(high_user_id <> low_user_id),
  CONSTRAINT unq_low_high_user_id UNIQUE(low_user_id, high_user_id)
);
