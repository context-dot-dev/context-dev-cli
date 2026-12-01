// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/context-dot-dev/context-dev-cli/internal/mocktest"
	"github.com/context-dot-dev/context-dev-cli/internal/requestflag"
)

func TestWebAnswers(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "answers",
			"--task", "Find the pricing page URL and plan names for context.dev.",
			"--controls", "{excludeSources: [string], sources: [string]}",
			"--json-format", "{pricing_page_url: bar, plans: bar}",
			"--mode", "fast",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1000, behavior: fail}",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webAnswers)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "answers",
			"--task", "Find the pricing page URL and plan names for context.dev.",
			"--controls.exclude-sources", "[string]",
			"--controls.sources", "[string]",
			"--json-format", "{pricing_page_url: bar, plans: bar}",
			"--mode", "fast",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1000",
			"--timeout-opts.behavior", "fail",
			"--zdr", "enabled",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"task: Find the pricing page URL and plan names for context.dev.\n" +
			"controls:\n" +
			"  excludeSources:\n" +
			"    - string\n" +
			"  sources:\n" +
			"    - string\n" +
			"json_format:\n" +
			"  pricing_page_url: bar\n" +
			"  plans: bar\n" +
			"mode: fast\n" +
			"policies:\n" +
			"  - pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e\n" +
			"tags:\n" +
			"  - production\n" +
			"  - team-alpha\n" +
			"timeoutOpts:\n" +
			"  milliseconds: 1000\n" +
			"  behavior: fail\n" +
			"zdr: enabled\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"web", "answers",
		)
	})
}

func TestWebExtractCompetitors(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "extract-competitors",
			"--domain", "xxx",
			"--num-competitors", "1",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1000, behavior: fail}",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webExtractCompetitors)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "extract-competitors",
			"--domain", "xxx",
			"--num-competitors", "1",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1000",
			"--timeout-opts.behavior", "fail",
			"--zdr", "enabled",
		)
	})
}

func TestWebExtractStyleguide(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "extract-styleguide",
			"--color-scheme", "light",
			"--direct-url", "https://example.com",
			"--domain", "xxx",
			"--max-age-ms", "0",
			"--policy", "string",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1, behavior: fail}",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webExtractStyleguide)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "extract-styleguide",
			"--color-scheme", "light",
			"--direct-url", "https://example.com",
			"--domain", "xxx",
			"--max-age-ms", "0",
			"--policy", "string",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1",
			"--timeout-opts.behavior", "fail",
			"--zdr", "enabled",
		)
	})
}

func TestWebScreenshot(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "screenshot",
			"--clear-popups=true",
			"--color-scheme", "light",
			"--country", "de",
			"--direct-url", "https://example.com",
			"--domain", "xxx",
			"--full-screenshot", "true",
			"--handle-cookie-popup=true",
			"--headers", "{foo: J!}",
			"--max-age-ms", "0",
			"--page", "login",
			"--scroll-offset", "0",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1, behavior: fail}",
			"--viewport", "{height: 240, width: 240}",
			"--wait-for-ms", "0",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webScreenshot)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "screenshot",
			"--clear-popups=true",
			"--color-scheme", "light",
			"--country", "de",
			"--direct-url", "https://example.com",
			"--domain", "xxx",
			"--full-screenshot", "true",
			"--handle-cookie-popup=true",
			"--headers", "{foo: J!}",
			"--max-age-ms", "0",
			"--page", "login",
			"--scroll-offset", "0",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1",
			"--timeout-opts.behavior", "fail",
			"--viewport.height", "240",
			"--viewport.width", "240",
			"--wait-for-ms", "0",
			"--zdr", "enabled",
		)
	})
}

func TestWebSearch(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "search",
			"--query", "Stripe API authentication",
			"--country", "af",
			"--description-max-characters", "0",
			"--exclude-domain", "xxx",
			"--freshness", "last_24_hours",
			"--highlights-options", "{enabled: true, maxCharacters: 100}",
			"--include-domain", "xxx",
			"--languages", "all",
			"--markdown-options", "{enabled: true, includeFrames: auto, includeImages: true, includeLinks: true, maxAgeMs: 0, pdf: {end: 1, shouldParse: true, start: 1}, shortenBase64Images: true, timeoutOpts: {milliseconds: 1, behavior: fail}, useMainContentOnly: true, waitForMs: 0}",
			"--num-results", "10",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1000, behavior: fail}",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webSearch)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "search",
			"--query", "Stripe API authentication",
			"--country", "af",
			"--description-max-characters", "0",
			"--exclude-domain", "xxx",
			"--freshness", "last_24_hours",
			"--highlights-options.enabled=true",
			"--highlights-options.max-characters", "100",
			"--include-domain", "xxx",
			"--languages", "all",
			"--markdown-options.enabled=true",
			"--markdown-options.include-frames", "auto",
			"--markdown-options.include-images=true",
			"--markdown-options.include-links=true",
			"--markdown-options.max-age-ms", "0",
			"--markdown-options.pdf", "{end: 1, shouldParse: true, start: 1}",
			"--markdown-options.shorten-base64-images=true",
			"--markdown-options.timeout-opts", "{milliseconds: 1, behavior: fail}",
			"--markdown-options.use-main-content-only=true",
			"--markdown-options.wait-for-ms", "0",
			"--num-results", "10",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1000",
			"--timeout-opts.behavior", "fail",
			"--zdr", "enabled",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"query: Stripe API authentication\n" +
			"country: af\n" +
			"descriptionMaxCharacters: 0\n" +
			"excludeDomains:\n" +
			"  - xxx\n" +
			"freshness: last_24_hours\n" +
			"highlightsOptions:\n" +
			"  enabled: true\n" +
			"  maxCharacters: 100\n" +
			"includeDomains:\n" +
			"  - xxx\n" +
			"languages: all\n" +
			"markdownOptions:\n" +
			"  enabled: true\n" +
			"  includeFrames: auto\n" +
			"  includeImages: true\n" +
			"  includeLinks: true\n" +
			"  maxAgeMs: 0\n" +
			"  pdf:\n" +
			"    end: 1\n" +
			"    shouldParse: true\n" +
			"    start: 1\n" +
			"  shortenBase64Images: true\n" +
			"  timeoutOpts:\n" +
			"    milliseconds: 1\n" +
			"    behavior: fail\n" +
			"  useMainContentOnly: true\n" +
			"  waitForMs: 0\n" +
			"numResults: 10\n" +
			"policies:\n" +
			"  - pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e\n" +
			"tags:\n" +
			"  - production\n" +
			"  - team-alpha\n" +
			"timeoutOpts:\n" +
			"  milliseconds: 1000\n" +
			"  behavior: fail\n" +
			"zdr: enabled\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"web", "search",
		)
	})
}

func TestWebWebCrawlMd(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "web-crawl-md",
			"--url", "https://example.com",
			"--country", "de",
			"--custom-proxy", "{host: host, port: 1, password: x, username: x}",
			"--exclude-selector", "[x]",
			"--exclude-url-regex", "/tag/|/author/",
			"--follow-subdomains=true",
			"--include-frames", "auto",
			"--include-images=true",
			"--include-links=true",
			"--include-selector", "[x]",
			"--max-age-ms", "0",
			"--max-depth", "0",
			"--max-pages", "10",
			"--pdf", "{end: 1, ocr: true, shouldParse: true, start: 1}",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--settle-animations=true",
			"--shorten-base64-images=true",
			"--source-preference", "html-conversion",
			"--stop-after-ms", "10000",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts", "{milliseconds: 1000, behavior: fail}",
			"--url-regex", "^https?://[^/]+/blog/",
			"--use-main-content-only=true",
			"--wait-for-ms", "0",
			"--zdr", "enabled",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(webWebCrawlMd)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"web", "web-crawl-md",
			"--url", "https://example.com",
			"--country", "de",
			"--custom-proxy.host", "host",
			"--custom-proxy.port", "1",
			"--custom-proxy.password", "x",
			"--custom-proxy.username", "x",
			"--exclude-selector", "[x]",
			"--exclude-url-regex", "/tag/|/author/",
			"--follow-subdomains=true",
			"--include-frames", "auto",
			"--include-images=true",
			"--include-links=true",
			"--include-selector", "[x]",
			"--max-age-ms", "0",
			"--max-depth", "0",
			"--max-pages", "10",
			"--pdf.end", "1",
			"--pdf.ocr=true",
			"--pdf.should-parse=true",
			"--pdf.start", "1",
			"--policy", "pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e",
			"--settle-animations=true",
			"--shorten-base64-images=true",
			"--source-preference", "html-conversion",
			"--stop-after-ms", "10000",
			"--tag", "production",
			"--tag", "team-alpha",
			"--timeout-opts.milliseconds", "1000",
			"--timeout-opts.behavior", "fail",
			"--url-regex", "^https?://[^/]+/blog/",
			"--use-main-content-only=true",
			"--wait-for-ms", "0",
			"--zdr", "enabled",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"url: https://example.com\n" +
			"country: de\n" +
			"customProxy:\n" +
			"  host: host\n" +
			"  port: 1\n" +
			"  password: x\n" +
			"  username: x\n" +
			"excludeSelectors:\n" +
			"  - x\n" +
			"excludeUrlRegex: /tag/|/author/\n" +
			"followSubdomains: true\n" +
			"includeFrames: auto\n" +
			"includeImages: true\n" +
			"includeLinks: true\n" +
			"includeSelectors:\n" +
			"  - x\n" +
			"maxAgeMs: 0\n" +
			"maxDepth: 0\n" +
			"maxPages: 10\n" +
			"pdf:\n" +
			"  end: 1\n" +
			"  ocr: true\n" +
			"  shouldParse: true\n" +
			"  start: 1\n" +
			"policies:\n" +
			"  - pol_3f9c2a7e5b8d4c1f9a6e0b2d7c4f8a1e\n" +
			"settleAnimations: true\n" +
			"shortenBase64Images: true\n" +
			"sourcePreference:\n" +
			"  - html-conversion\n" +
			"stopAfterMs: 10000\n" +
			"tags:\n" +
			"  - production\n" +
			"  - team-alpha\n" +
			"timeoutOpts:\n" +
			"  milliseconds: 1000\n" +
			"  behavior: fail\n" +
			"urlRegex: ^https?://[^/]+/blog/\n" +
			"useMainContentOnly: true\n" +
			"waitForMs: 0\n" +
			"zdr: enabled\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"web", "web-crawl-md",
		)
	})
}
