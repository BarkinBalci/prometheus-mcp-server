//go:build integration

// Package fixtures holds the Prometheus configuration the integration tests
// run against.
package fixtures

// Config scrapes Prometheus itself and a target that refuses connections.
const Config = `
global:
  scrape_interval: 1s
  evaluation_interval: 1s
rule_files: [/etc/prometheus/rules.yml]
scrape_configs:
  - job_name: prometheus
    static_configs: [{targets: ["localhost:9090"]}]
  - job_name: broken
    static_configs: [{targets: ["localhost:1"]}]
`

// Rules record three shop_orders series, and one firing and one pending alert.
const Rules = `
groups:
  - name: shop
    rules:
      - {record: shop_orders, expr: vector(30), labels: {status: paid}}
      - {record: shop_orders, expr: vector(20), labels: {status: sent}}
      - {record: shop_orders, expr: vector(10), labels: {status: new}}
      - alert: ShopBusy
        expr: vector(1)
        labels: {severity: warning}
        annotations: {summary: Many orders}
      - alert: ShopSlow
        expr: vector(1)
        for: 1h
`
