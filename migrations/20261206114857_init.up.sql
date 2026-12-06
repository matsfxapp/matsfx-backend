-- create "users" table
CREATE TABLE "users" ("id" uuid NOT NULL, "username" character varying NOT NULL, "display_name" character varying NOT NULL, "password_hash" character varying NOT NULL, "bio" character varying NOT NULL DEFAULT '', "avatar_key" character varying NULL, "banner_key" character varying NULL, "role" character varying NOT NULL DEFAULT 'user', "created_at" timestamptz NOT NULL, PRIMARY KEY ("id"));
-- create index "users_username_key" to table: "users"
CREATE UNIQUE INDEX "users_username_key" ON "users" ("username");
