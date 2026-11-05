package database_initialization

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// Tables for the mailbox self-service portal, automation flows, outbound
// webhooks, API keys and per-domain sending limits.
func init() {
	registerHandler(func() {
		sqlList := []string{
			`CREATE TABLE IF NOT EXISTS mailbox_autoreply (
				username VARCHAR(255) PRIMARY KEY,
				enabled SMALLINT NOT NULL DEFAULT 0,
				subject TEXT NOT NULL DEFAULT '',
				body TEXT NOT NULL DEFAULT '',
				start_date VARCHAR(10) NOT NULL DEFAULT '',
				end_date VARCHAR(10) NOT NULL DEFAULT '',
				days INTEGER NOT NULL DEFAULT 1,
				update_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,

			`CREATE TABLE IF NOT EXISTS automation_flows (
				id SERIAL PRIMARY KEY,
				name VARCHAR(128) NOT NULL,
				status SMALLINT NOT NULL DEFAULT 0,
				trigger_type VARCHAR(32) NOT NULL,
				trigger_group_id INTEGER NOT NULL DEFAULT 0,
				trigger_tag_id INTEGER NOT NULL DEFAULT 0,
				trigger_task_id INTEGER NOT NULL DEFAULT 0,
				steps TEXT NOT NULL DEFAULT '[]',
				last_scan_time INTEGER NOT NULL DEFAULT 0,
				create_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
				update_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,
			`CREATE TABLE IF NOT EXISTS automation_runs (
				id BIGSERIAL PRIMARY KEY,
				flow_id INTEGER NOT NULL REFERENCES automation_flows(id) ON DELETE CASCADE,
				contact_email VARCHAR(320) NOT NULL,
				group_id INTEGER NOT NULL DEFAULT 0,
				step_index INTEGER NOT NULL DEFAULT 0,
				next_run_at INTEGER NOT NULL DEFAULT 0,
				status VARCHAR(16) NOT NULL DEFAULT 'waiting',
				sent_count INTEGER NOT NULL DEFAULT 0,
				last_sent_at INTEGER NOT NULL DEFAULT 0,
				attempts INTEGER NOT NULL DEFAULT 0,
				last_error TEXT NOT NULL DEFAULT '',
				create_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
				update_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
				UNIQUE (flow_id, contact_email)
			)`,
			`CREATE INDEX IF NOT EXISTS automation_runs_due ON automation_runs (status, next_run_at)`,
			`ALTER TABLE automation_runs ADD COLUMN IF NOT EXISTS last_sent_at INTEGER NOT NULL DEFAULT 0`,
			`ALTER TABLE automation_runs ADD COLUMN IF NOT EXISTS attempts INTEGER NOT NULL DEFAULT 0`,

			`CREATE TABLE IF NOT EXISTS webhook_endpoints (
				id SERIAL PRIMARY KEY,
				name VARCHAR(128) NOT NULL,
				url TEXT NOT NULL,
				secret VARCHAR(128) NOT NULL DEFAULT '',
				events TEXT NOT NULL DEFAULT '',
				active SMALLINT NOT NULL DEFAULT 1,
				last_status INTEGER NOT NULL DEFAULT 0,
				last_error TEXT NOT NULL DEFAULT '',
				last_sent_at INTEGER NOT NULL DEFAULT 0,
				create_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
				update_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,
			`CREATE TABLE IF NOT EXISTS webhook_queue (
				id BIGSERIAL PRIMARY KEY,
				endpoint_id INTEGER NOT NULL REFERENCES webhook_endpoints(id) ON DELETE CASCADE,
				event VARCHAR(32) NOT NULL,
				payload TEXT NOT NULL,
				attempts INTEGER NOT NULL DEFAULT 0,
				next_try_at INTEGER NOT NULL DEFAULT 0,
				status VARCHAR(16) NOT NULL DEFAULT 'pending',
				last_error TEXT NOT NULL DEFAULT '',
				create_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,
			`CREATE INDEX IF NOT EXISTS webhook_queue_due ON webhook_queue (status, next_try_at)`,
			`CREATE TABLE IF NOT EXISTS webhook_cursor (
				name VARCHAR(32) PRIMARY KEY,
				last_id BIGINT NOT NULL DEFAULT 0
			)`,

			`CREATE TABLE IF NOT EXISTS api_keys (
				id SERIAL PRIMARY KEY,
				name VARCHAR(128) NOT NULL,
				key_prefix VARCHAR(16) NOT NULL,
				key_hash VARCHAR(64) NOT NULL UNIQUE,
				account_id INTEGER NOT NULL,
				rate_limit INTEGER NOT NULL DEFAULT 60,
				expires_at INTEGER NOT NULL DEFAULT 0,
				active SMALLINT NOT NULL DEFAULT 1,
				last_used_at INTEGER NOT NULL DEFAULT 0,
				create_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,

			`CREATE TABLE IF NOT EXISTS domain_send_limits (
				domain VARCHAR(255) PRIMARY KEY,
				hourly_limit INTEGER NOT NULL DEFAULT 0,
				daily_limit INTEGER NOT NULL DEFAULT 0,
				update_time INTEGER NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())
			)`,
		}

		for _, sql := range sqlList {
			if _, err := g.DB().Exec(context.Background(), sql); err != nil {
				g.Log().Error(context.Background(), "Failed to create platform feature tables:", err)
				return
			}
		}
	})
}
