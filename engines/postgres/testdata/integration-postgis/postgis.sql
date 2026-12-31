DROP EVENT TRIGGER IF EXISTS bering_ddl_audit;
DROP EXTENSION IF EXISTS postgis CASCADE;
DROP EXTENSION IF EXISTS hstore CASCADE;
DROP SCHEMA IF EXISTS bering_spatial CASCADE;
DROP SCHEMA IF EXISTS bering_app CASCADE;
DROP SCHEMA IF EXISTS bering_ext CASCADE;
DROP SCHEMA IF EXISTS bering_unsupported CASCADE;
DROP SCHEMA IF EXISTS tiger CASCADE;
DROP SCHEMA IF EXISTS tiger_data CASCADE;
DROP SCHEMA IF EXISTS topology CASCADE;
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
CREATE SCHEMA bering_spatial;
COMMENT ON SCHEMA public IS 'Public schema';
COMMENT ON SCHEMA bering_spatial IS 'Spatial schema';

CREATE EXTENSION postgis WITH SCHEMA public;
COMMENT ON EXTENSION postgis IS 'Spatial database';

CREATE TABLE public.places (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    location public.geometry(PointZ, 4326) NOT NULL,
    area public.geography(Polygon, 4326),
    route public.geometry(LineStringZM, 4326)[],
    sample public.geography(Point, 4326)[],
    shape public.geometry[]
);
COMMENT ON TABLE public.places IS 'Spatial places';
COMMENT ON COLUMN public.places.location IS 'PointZ location';
COMMENT ON COLUMN public.places.area IS 'Polygon area';
COMMENT ON COLUMN public.places.route IS 'LineStringZM route array';
COMMENT ON COLUMN public.places.sample IS 'Geography point array';
COMMENT ON COLUMN public.places.shape IS 'Generic geometry array';

CREATE INDEX places_location_gist ON public.places USING gist (location gist_geometry_ops_2d);
COMMENT ON INDEX places_location_gist IS 'Location spatial index';
CREATE INDEX places_area_gist ON public.places USING gist (area);
