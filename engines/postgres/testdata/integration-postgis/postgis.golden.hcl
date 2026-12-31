schema "bering_spatial" {
  comment = "Spatial schema"
}

schema "public" {
  comment = "Public schema"
}

extension "postgis" {
  schema  = schema.public
  version = "3.4.3"
  comment = "Spatial database"
}

table "places" {
  schema  = schema.public
  comment = "Spatial places"

  column "id" {
    type = bigint
    null = false

    identity {
      kind = "always"
    }
  }

  column "name" {
    type = text
    null = false
  }

  column "location" {
    type    = geometry(PointZ, 4326)
    null    = false
    comment = "PointZ location"
  }

  column "area" {
    type    = geography(Polygon, 4326)
    comment = "Polygon area"
  }

  column "route" {
    type    = "geometry(LineStringZM, 4326)[]"
    comment = "LineStringZM route array"
  }

  column "sample" {
    type    = "geography(Point, 4326)[]"
    comment = "Geography point array"
  }

  column "shape" {
    type    = "geometry[]"
    comment = "Generic geometry array"
  }

  primary_key "places_pkey" {
    columns = [column.id]
  }

  index "places_area_gist" {
    method = "gist"
    entries = [
      {
        column  = column.area
        opclass = "gist_geography_ops"
        order   = "asc"
        nulls   = "last"
      }
    ]
  }

  index "places_location_gist" {
    method = "gist"
    entries = [
      {
        column  = column.location
        opclass = "gist_geometry_ops_2d"
        order   = "asc"
        nulls   = "last"
      }
    ]
    comment = "Location spatial index"
  }
}
