SELECT n.nspname,
       c.relname,
       con.conname,
       con.contype::text,
       ARRAY(
         SELECT a.attname
         FROM unnest(con.conkey) WITH ORDINALITY AS key_column(attnum, ordinal)
         JOIN pg_catalog.pg_attribute AS a
           ON a.attrelid = con.conrelid AND a.attnum = key_column.attnum
         ORDER BY key_column.ordinal
       ),
       COALESCE(ref_ns.nspname, ''),
       COALESCE(ref_table.relname, ''),
       CASE WHEN con.contype = 'f' THEN ARRAY(
         SELECT a.attname
         FROM unnest(con.confkey) WITH ORDINALITY AS ref_column(attnum, ordinal)
         JOIN pg_catalog.pg_attribute AS a
           ON a.attrelid = con.confrelid AND a.attnum = ref_column.attnum
         ORDER BY ref_column.ordinal
       ) ELSE ARRAY[]::text[] END,
       CASE WHEN con.contype = 'f' THEN con.confdeltype::text ELSE '' END,
       CASE WHEN con.contype = 'f' THEN con.confupdtype::text ELSE '' END,
       CASE WHEN con.contype = 'f' THEN con.confmatchtype::text ELSE '' END,
       CASE WHEN con.contype = 'c'
            THEN COALESCE(pg_catalog.pg_get_expr(con.conbin, con.conrelid), '')
            ELSE '' END
FROM pg_catalog.pg_constraint AS con
JOIN pg_catalog.pg_class AS c ON c.oid = con.conrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
LEFT JOIN pg_catalog.pg_class AS ref_table ON ref_table.oid = con.confrelid
LEFT JOIN pg_catalog.pg_namespace AS ref_ns ON ref_ns.oid = ref_table.relnamespace
WHERE con.contype IN ('p', 'u', 'f', 'c')
  AND c.relkind = 'r'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname, con.conname
