CREATE TABLE IF NOT EXISTS "public"."stage_status" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "stage_id" UUID NOT NULL REFERENCES stages(id) ON DELETE CASCADE ON UPDATE CASCADE,
    "name" VARCHAR(200) NOT NULL,
    "sla" integer,
    "uom" VARCHAR(200) NOT NULL,
    "is_active" boolean DEFAULT false NOT NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP
)