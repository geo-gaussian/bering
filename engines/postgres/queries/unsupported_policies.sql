SELECT n.nspname,
       c.relname,
       policy.polname
FROM pg_catalog.pg_policy AS policy
JOIN pg_catalog.pg_class AS c ON c.oid = policy.polrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS policy_dep
    WHERE policy_dep.classid = 'pg_catalog.pg_policy'::regclass
      AND policy_dep.objid = policy.oid
      AND policy_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname, policy.polname
