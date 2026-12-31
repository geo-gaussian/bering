SELECT event_trigger.evtname
FROM pg_catalog.pg_event_trigger AS event_trigger
WHERE NOT EXISTS (
  SELECT 1
  FROM pg_catalog.pg_depend AS extension_dep
  WHERE extension_dep.classid = 'pg_catalog.pg_event_trigger'::regclass
    AND extension_dep.objid = event_trigger.oid
    AND extension_dep.deptype = 'e'
)
ORDER BY event_trigger.evtname
