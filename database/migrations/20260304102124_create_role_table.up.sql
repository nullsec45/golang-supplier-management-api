CREATE TABLE "public"."roles" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "name" character varying(255) NOT NULL,
    "guard_name" character varying(255) NOT NULL,
    "created_at" timestamp(0),
    "updated_at" timestamp(0)
)
WITH (oids = false);

CREATE UNIQUE INDEX roles_name_guard_name_unique ON public.roles (name, guard_name);