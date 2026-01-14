CREATE TABLE "images" (
    "id" BIGSERIAL PRIMARY KEY,
    "filename" TEXT NOT NULL,
    "path" TEXT NOT NULL,
    "size" BIGINT NOT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT now(),
    "deleted_at" TIMESTAMP NULL
);

