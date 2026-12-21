package db

import "github.com/jmoiron/sqlx"

// Small repairs of what earlier versions stored. They run at every start and change nothing the second time.

// hideOldSecrets takes the secrets out of addresses kept in the error log before v2.1.102 (a connector's key, a private
// OPDS address, a bug link, a wish feed): the log goes into bug reports.
func hideOldSecrets(d *sqlx.DB) error {
	for _, p := range []string{"/mcp/", "/opds/", "/bugs/", "/feed/wishes/"} {
		if _, err := d.Exec(`UPDATE error_log SET path = ? || '(token)' WHERE path LIKE ? || '%' AND path NOT LIKE '%(token)%'
			AND path NOT LIKE '/opds/book/%' AND path NOT LIKE '/opds/search%'`, p, p); err != nil {
			return err
		}
	}
	return nil
}

// nameOldAgent: ratings and scans by an AI app were credited to "agent" before v2.1.100. Now they say "AI app", like those
// of an app that gives no name (store.AgentLabel).
func nameOldAgent(d *sqlx.DB) error {
	for _, q := range []string{
		`UPDATE books SET analysis_model = 'AI app' WHERE analysis_model = 'agent'`,
		`UPDATE books SET analysis_model = 'deep: AI app' WHERE analysis_model = 'deep: agent'`,
		`UPDATE deep_reads SET model = 'AI app' WHERE model = 'agent'`,
		`UPDATE rating_feedback SET model = 'AI app' WHERE model = 'agent'`,
		`UPDATE rating_feedback SET model = 'deep: AI app' WHERE model = 'deep: agent'`,
	} {
		if _, err := d.Exec(q); err != nil {
			return err
		}
	}
	return nil
}
