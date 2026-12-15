# V2ray Template

## Usage
- Can be used to send completely prepared config to users and avoid application default values.

## Config Template
- With the config template, you can change things like routing and rules.

## Settings Template
You can change some values in custom configs depending on the streamSettings type that is not accessible directly from the dashboard.

For example, you can change these values for gRPC configs (you can change anything that is part of netSettings except those accessible from the dashboard).
```json
{
  "grpcSettings": {
    "idle_timeout": 60,
    "health_check_timeout": 20,
    "permit_without_stream": false,
    "initial_windows_size": 0
  }
}
```
### supported network type
| network     | support |
|-------------|--------:|
| WebSocket   |       ✅ |
| gRPC        |       ✅ |
| http        |       ✅ |
| h2          |       ✅ |
| kcp         |       ✅ |
| tcp         |       ✅ |
| httpupgrade |       ✅ |
| splithttp   |       ✅ |

## How To Use
Rebecca ships its default templates inside the panel binary. A panel update always brings the newest default V2ray templates with it, and nothing is read from disk while a template uses the built-in default.

To use your own files:
1. Create a directory for your templates, for example `/var/lib/rebecca/templates/`, and put your V2ray files in `v2ray/` inside it. If you are using Docker, make sure the container can read this folder.
2. Open **Settings > Subscriptions** in the dashboard and set **Custom templates directory** to that directory.
3. For each V2ray template, turn off **Use built-in default** and enter the file name relative to the directory, for example `v2ray/default.json` and `v2ray/settings.json`.
4. Save. Template files are read on every request, so later edits to the files do not need a restart.

Templates whose **Use built-in default** switch stays on keep using the version inside the binary. If a custom file is missing, Rebecca falls back to the built-in one. Admin overrides can set their own switch and file names.

## Docs
you can use these docs to find out how to modify template files

[Xray Docs](https://xtls.github.io/en/) \
[Xray Examples](https://github.com/XTLS/Xray-examples) \
[Xray Examples](https://github.com/chika0801/Xray-examples) Unofficial 
