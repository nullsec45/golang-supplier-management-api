ALTER TABLE "public"."role_has_permissions" 
    DROP CONSTRAINT IF EXISTS "role_has_permissions_role_id_foreign";

ALTER TABLE "public"."role_has_permissions" 
    DROP CONSTRAINT IF EXISTS "role_has_permissions_permission_id_foreign
    
DROP TABLE IF EXISTS "role_has_permissions";

