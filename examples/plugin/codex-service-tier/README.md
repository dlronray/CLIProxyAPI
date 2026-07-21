# Codex Service Tier Plugin

This plugin is a request normalizer for Codex outbound requests.

When the plugin is enabled and `fast` is set to `true`, it sets the top-level `service_tier` field to `priority` for requests where:

- `req.ToFormat` is `codex`
- `req.Model` matches an entry in `models` (case-insensitive; defaults to `gpt-5.5` and `gpt-5.6-sol` when `models` is omitted)

Requests that do not match these conditions are returned unchanged.

## Configuration

Add the plugin under `plugins.configs`:

```yaml
plugins:
  configs:
    codex-service-tier:
      enabled: true
      priority: 1
      fast: false
      models:
        - gpt-5.5
        - gpt-5.6-sol
```

`fast` is a boolean field. Set it to `true` to enable priority service tier shaping for matching Codex requests. `models` is an optional string list overriding the default matched models.
