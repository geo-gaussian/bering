DROP EVENT TRIGGER IF EXISTS bering_ddl_audit;
DROP EXTENSION IF EXISTS postgis CASCADE;
DROP EXTENSION IF EXISTS hstore CASCADE;
DROP SCHEMA IF EXISTS bering_app CASCADE;
DROP SCHEMA IF EXISTS bering_ext CASCADE;
DROP SCHEMA IF EXISTS bering_unsupported CASCADE;
DROP SCHEMA IF EXISTS bering_spatial CASCADE;
DROP SCHEMA IF EXISTS tiger CASCADE;
DROP SCHEMA IF EXISTS tiger_data CASCADE;
DROP SCHEMA IF EXISTS topology CASCADE;
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
CREATE SCHEMA bering_unsupported;
COMMENT ON SCHEMA public IS 'Public schema';
COMMENT ON SCHEMA bering_unsupported IS 'Unsupported schema';

CREATE TABLE public.base_table (id bigint PRIMARY KEY);

CREATE VIEW bering_unsupported.active_view AS SELECT id FROM public.base_table;
CREATE MATERIALIZED VIEW bering_unsupported.sales_mv AS SELECT id FROM public.base_table;
CREATE TABLE bering_unsupported.parent (id bigint) PARTITION BY RANGE (id);
CREATE TABLE bering_unsupported.parent_low PARTITION OF bering_unsupported.parent
    FOR VALUES FROM (0) TO (100);

CREATE TABLE public.locked_table (id bigint PRIMARY KEY, tenant_id bigint NOT NULL);
ALTER TABLE public.locked_table ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_policy ON public.locked_table USING (tenant_id = 1);

CREATE FUNCTION public.audit_trigger() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RETURN NEW;
END;
$$;
CREATE TRIGGER base_audit BEFORE INSERT ON public.base_table
    FOR EACH ROW EXECUTE FUNCTION public.audit_trigger();

CREATE FUNCTION public.audit_ddl() RETURNS event_trigger LANGUAGE plpgsql AS $$
BEGIN
    NULL;
END;
$$;
CREATE EVENT TRIGGER bering_ddl_audit ON ddl_command_end EXECUTE FUNCTION public.audit_ddl();

CREATE FUNCTION bering_unsupported.do_work() RETURNS integer LANGUAGE sql AS 'SELECT 1';
CREATE DOMAIN bering_unsupported.email_domain AS text;
CREATE TYPE bering_unsupported.address AS (street text, city text);
CREATE TYPE bering_unsupported.period AS RANGE (subtype = timestamp);
