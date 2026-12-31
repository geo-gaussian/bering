SELECT n.nspname,
       c.relname,
       a.attname,
       pg_catalog.format_type(a.atttypid, a.atttypmod),
       NOT a.attnotnull,
       COALESCE(pg_catalog.pg_get_expr(default_value.adbin, default_value.adrelid), ''),
       a.attidentity::text,
       identity_sequence.seqstart,
       identity_sequence.seqincrement,
       (
         a.attidentity = ''
         AND COALESCE(pg_catalog.pg_get_expr(default_value.adbin, default_value.adrelid), '')
             LIKE 'nextval(%'
         AND EXISTS (
           SELECT 1
           FROM pg_catalog.pg_depend AS serial_dep
           JOIN pg_catalog.pg_class AS serial_sequence
             ON serial_sequence.oid = serial_dep.objid
            AND serial_sequence.relkind = 'S'
           WHERE serial_dep.classid = 'pg_catalog.pg_class'::regclass
             AND serial_dep.refclassid = 'pg_catalog.pg_class'::regclass
             AND serial_dep.refobjid = a.attrelid
             AND serial_dep.refobjsubid = a.attnum
             AND serial_dep.deptype = 'a'
         )
       ) AS is_serial,
       COALESCE(pg_catalog.col_description(a.attrelid, a.attnum), '')
FROM pg_catalog.pg_attribute AS a
JOIN pg_catalog.pg_class AS c ON c.oid = a.attrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace
LEFT JOIN pg_catalog.pg_attrdef AS default_value
  ON default_value.adrelid = a.attrelid
 AND default_value.adnum = a.attnum
LEFT JOIN pg_catalog.pg_depend AS identity_dep
  ON identity_dep.classid = 'pg_catalog.pg_class'::regclass
 AND identity_dep.refclassid = 'pg_catalog.pg_class'::regclass
 AND identity_dep.refobjid = a.attrelid
 AND identity_dep.refobjsubid = a.attnum
 AND identity_dep.deptype = 'i'
LEFT JOIN pg_catalog.pg_class AS identity_class
  ON identity_class.oid = identity_dep.objid
 AND identity_class.relkind = 'S'
LEFT JOIN pg_catalog.pg_sequence AS identity_sequence
  ON identity_sequence.seqrelid = identity_class.oid
WHERE c.relkind = 'r'
  AND a.attnum > 0
  AND NOT a.attisdropped
  AND n.nspname NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
  AND n.nspname !~ '^pg_(temp|toast_temp)_'
  AND NOT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_depend AS extension_dep
    WHERE extension_dep.classid = 'pg_catalog.pg_class'::regclass
      AND extension_dep.objid = c.oid
      AND extension_dep.deptype = 'e'
  )
ORDER BY n.nspname, c.relname, a.attnum
