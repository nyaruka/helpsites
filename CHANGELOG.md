## v26.3.21 (2026-12-17)
 * Update gocommon to v1.102.2, phonenumbers to v2.1.2 and other dependencies
 * Use a GitHub App token for CLA signatures instead of a personal access token
 * Pull CI images through mirror.gcr.io
 * Limit the permissions of workflow tokens

## v26.3.20 (2026-12-07)
 * Make DomainsRefresh a duration
 * Let Code Review run on PRs opened by the Roost agents
 * Stop naming channels_channel.is_active in tests

## v26.3.19 (2026-12-03)
 * Read deleted_on to tell whether a channel is deleted, and test that a site's chat channel resolves and a deleted one doesn't
 * Update test database dump and stop writing knowledge_article.is_active in tests

## v26.3.18 (2026-12-01)
 * Read deleted_on for knowledge sources and articles, and test that a deleted source or section hides its site and articles

## v26.3.17 (2026-11-30)
 * Fix site query selecting dropped orgs_org.is_active column

## v26.3.16 (2026-11-24)
 * Make the database pool size configurable, defaulting to 8 open and 2 idle connections

## v26.3.15 (2026-11-20)
 * Set a maximum lifetime on database connections
 * Run CI against PostgreSQL 18 and regenerate the test database dump with pg_dump 18

## v26.3.14 (2026-11-19)
 * Record article views as tallies and rank popular articles by them
 * Stop the review workflow adding Claude Code attribution

## v26.3.13 (2026-10-21)
 * Serve a sitemap of each site's pages and images, and a robots.txt that points to it
 * List only articles in sections in the sitemap, on a normalized host, and test its images directly

## v26.3.12 (2026-10-20)
 * Don't report a request failing as an error when it's because the client went away due to cancellation
 * Update to vkutil v0.30.0 for default connection timeouts

## v26.3.11 (2026-10-13)
 * Redirect old index pages to the site's home page
 * Disable review progress tracking and bump the review model to Opus 5.5
 * Drop .gitignore entries for the retired deploy tooling

## v26.3.10 (2026-09-30)
 * Serve a site's own favicon, or an open book by default

## v26.3.9 (2026-09-29)
 * List an article once however its chunks clean up, and keep underscores inside words
 * Only strip column styles from a table row made entirely of them
 * Strip markdown and the title prefix from search result snippets
 * Switch CHANGELOG headers to ATX style

## v26.3.8 (2026-09-28)
 * Claim per-test valkey databases with assertvk.ClaimDB, coordinated with other projects' tests

## v26.3.7 (2026-09-28)
 * Rely on mailroom to limit knowledge searches to the site's source
 * Remove text search fallback from help site search
 * Don't cache search results when mailroom errors

## v26.3.6 (2026-09-23)
 * Restrict knowledge searches to the site's source

## v26.3.5 (2026-09-23)
 * Leave creating the certificates table to the platform and fail startup if it's missing

## v26.3.4 (2026-09-22)
 * Resolve storage images and style palette columns when serving articles
 * Require the storage URL to be configured rather than defaulting it

## v26.3.3 (2026-09-22)
 * Rename the internal listener's preview token to an auth token
 * Fix the site settings link

## v26.3.2 (2026-09-22)
 * Move the module to /v26 and replace the built-in Sentry integration with hooks
 * Trim the README

## v26.3.1 (2026-09-22)
 * Drop the mailroom probe from the startup connection check

## v26.3.0 (2026-09-22)
 * Initial version: on-demand TLS and page rendering for help sites on their own domains
 * Store certificates in DynamoDB, named by a table prefix, and create the table on startup
 * Test connections to backing services at startup
 * Add Sentry error reporting

