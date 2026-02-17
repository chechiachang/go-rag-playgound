# meowth Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-01-13

## Active Technologies
- Go 1.21+ + logrus (logging), viper (config), slack-go (Slack SDK), testify (testing) (002-event-debug-logging)
- Local filesystem for payload fixture writes (configurable directory, default `./event_payloads`) (002-event-debug-logging)
- Go 1.21+ + langchaingo (OpenAI Functions agent, Calculator), logrus, testify (004-langchaingo-tools)
- N/A (stateless per request) (004-langchaingo-tools)
- Go 1.21+ + slack-go for history fetch, langchaingo (OpenAI functions agent), logrus, testify (005-channel-history-tool)
- N/A (fetch-on-demand; no persistence) (005-channel-history-tool)
- Go 1.21+ + slack-go, langchaingo, langfuse-go, logrus, viper, testify (007-langfuse-tracking)
- None (stateless telemetry) (007-langfuse-tracking)
- Go 1.21 + viper (config), logrus (logging), slack-go, langchaingo, langfuse client, testify (tests) (008-yaml-config)
- None (in-memory config only) (008-yaml-config)
- Go 1.21+ (existing project, no language change). + `github.com/slack-go/slack`/`socketmode`, `github.com/tmc/langchaingo`, `github.com/jomei/notionapi`, `github.com/sirupsen/logrus`, `github.com/spf13/viper`, Langfuse client dependency already in place. (010-add-notion-integration)
- In-memory caches for accessible pages/databases (maps keyed by database IDs) plus persisted YAML configs. (010-add-notion-integration)

- Go 1.21+ + github.com/slack-go/slack (Slack SDK), github.com/joho/godotenv (.env loading), github.com/spf13/viper (configuration), github.com/sirupsen/logrus (logging) (001-slack-app)

## Project Structure

```text
src/
tests/
```

## Commands

# Add commands for Go 1.21+

## Code Style

Go 1.21+: Follow standard conventions

## Recent Changes
- 010-add-notion-integration: Added Go 1.21+ (existing project, no language change). + `github.com/slack-go/slack`/`socketmode`, `github.com/tmc/langchaingo`, `github.com/jomei/notionapi`, `github.com/sirupsen/logrus`, `github.com/spf13/viper`, Langfuse client dependency already in place.
- 009-extract-block-text: Added [if applicable, e.g., PostgreSQL, CoreData, files or N/A]
- 008-yaml-config: Added Go 1.21 + viper (config), logrus (logging), slack-go, langchaingo, langfuse client, testify (tests)


<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
