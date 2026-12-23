# network/nslookup

Resolves DNS records through Go's default resolver using the host configuration. Returns a JSON object with `host` and `records`, an array of type and value pairs. A hostname with an address and no records of the requested type returns an empty array. A missing hostname returns `HOST: no such host`.

The tool supports `A`, `AAAA`, `TXT`, `MX`, `NS` and `CNAME`. The default `ANY` runs these lookups in turn. All lookups and the optional address check share one deadline. When the deadline expires, the tool returns a timeout error.

## Input Schema

```json
{
  "type": "object",
  "properties": {
    "host": {
      "type": "string"
    },
    "record_type": {
      "type": "string",
      "description": "Record type: A, AAAA, TXT, MX, CNAME, NS or ANY. Defaults to ANY."
    },
    "timeout": {
      "type": "integer",
      "minimum": 1,
      "maximum": 20,
      "default": 5,
      "description": "Deadline for the entire request, in seconds."
    }
  },
  "required": ["host"]
}
```
