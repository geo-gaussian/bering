SELECT n.nspname,
       extension.extname,
       extension.extversion,
       COALESCE(pg_catalog.obj_description(extension.oid, 'pg_extension'), '')
FROM pg_catalog.pg_extension AS extension
JOIN pg_catalog.pg_namespace AS n ON n.oid = extension.extnamespace
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
ORDER BY n.nspname, extension.extname
