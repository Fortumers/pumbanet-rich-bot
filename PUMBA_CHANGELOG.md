# Pumba.NET - personalized account card (2.0.3-pumba.3)

- Renders a PNG in memory for the individual private chat on the account menu, listing every active linked subscription, expiration (UTC), remaining days, and unlimited terms. Flags three days or fewer. Current Telegram first/last name and username come from allowed getChat.
- Mikan's current Bot API proxy does not expose getUserProfilePhotos/getFile or file download, so the profile badge is a monogram; no profile picture scraping or extra credentials. No personal information is put into a public URL, build, storage or logs.
- Optional rich media edit with an attached PNG; ordinary Rich Message menu remains as fallback on rejection. No new permissions or changes to payment or subscription authority. Disable with PUMBANET_PROFILE_CARD=0.
- Existing menu, settings, SDK key and store must be preserved during upgrade. Live rendering must be tested after the release.
# Pumba.NET - compact Rich Bot (2.0.3-pumba.2)

Custom local derivative of looksmm/mikan-subs-bot v2.0.2 (commit c735c259a7080aca4a58466284281a3b4f350c5d). Original attribution and sources are retained. This is not an official release of Mikan or of the upstream addon.

## Changes
- Rich Message HTML button rows on the custom interactive menu and native tariff catalogs.
- Dynamic sale tariffs are laid out in two columns, using original tariff IDs, prices and callbacks from Mikan.
- Premium emoji are not required for rich buttons; native copy and WebApp actions remain normal keyboard buttons.
- The initial native menu is usable before optional rich editing. If Telegram refuses a rich edit, the legacy keyboard remains/returns. HTTP 429 and network errors are not repeated as alternate actions.
- Regular payment, subscription, device, renewal and authorization logic is unchanged. No new permissions, tokens, server endpoints, providers or billing authorization.
- Opt out with PUMBANET_RICH_MENU=0 in the worker environment.

## Tests
Run go test ./... and go vet ./... with Go 1.27. A fake Telegram HTTP server verifies rich payloads, callback preservation, native WebApp/copy controls and 400/403/429 fallback. This does not claim live Telegram rendering has been tested.

## Deployment
The existing Mikan protocol 2 add-on requires a container image and a release manifest with its matching immutable digest. The upstream release workflow builds linux/amd64 and linux/arm64; use a separate authorized registry/repository and a custom release tag v2.0.3-pumba.2. Do not point a manifest at the upstream image (it would run unmodified upstream code). Sign with your own trusted key; never impersonate upstream or disable signature verification. The local install UI for Mikan protocol 3 is not a direct protocol 2 ZIP uploader.

The new add-on ID pumbanet-rich allows side-by-side installation: Mikan pins an installed add-on ID to its original source. Export and import menu/settings/auto rules, verify SDK access and preserve legacy KV data; do not delete the original add-on. Do not uninstall the existing add-on to install this build: uninstall can erase its stored data. Do not switch production bot holder until an approved test environment has verified all callback and payment paths. Keep original add-on available for rollback. The installed panel's v0.5.4.0-rc.2 proxy allows editMessageText but does not allow sendRichMessage, so this version uses existing documented edits; if it rejects rich_message, native menus still work. Do not grant additional access just to enable this feature.

No credentials or real customer information are contained in this repository or build.

## Attribution and license
Derived from Mikan (Miroshka000/mikan, v0.5.1.1-rc.3, GPL-3.0) and looksmm/mikan-subs-bot v2.0.2. The original source and attribution are preserved in this GitHub fork. The GPL-3.0 license text is reproduced from the pinned Mikan source; PumbaNET changes are distributed under GPL-3.0. No claim is made to ownership of earlier authors' contributions.
