CREATE TABLE "public"."user_has_roles" (
    "role_id" UUID NOT NULL,
    "user_id" UUID NOT NULL,
    CONSTRAINT "user_has_roles_pkey" PRIMARY KEY ("role_id", "user_id")
)
WITH (oids = false);

CREATE INDEX user_has_roles_index ON public.user_has_roles USING btree (user_id, role_id);

ALTER TABLE ONLY "public"."user_has_roles" ADD CONSTRAINT "user_has_roles_role_id_foreign" FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE NOT DEFERRABLE;

ALTER TABLE ONLY "public"."user_has_roles" ADD CONSTRAINT "user_has_roles_user_id_foreign" FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE NOT DEFERRABLE;
