import sys
with open("server.go","r") as f:
    content = f.read()

start = content.find('\tmux.HandleFunc("GET /pocket/status", func(w http.ResponseWriter, r *http.Request) {')
end_marker = '\n\t})\n\n\t// R33.8 P0-10:'
end = content.find(end_marker, start)
if start < 0 or end < 0:
    print("Could not find handler boundaries")
    sys.exit(1)
old_block = content[start:end+1]

new_block = '''	mux.HandleFunc("GET /pocket/status", func(w http.ResponseWriter, r *http.Request) {
		jmode, tasks, requests := "off", 0, 0
		if store != nil {
			jmode = "ok"
			if store.Broken() != nil {
				jmode = "unavailable"
			} else {
				snap := store.snapshot()
				tasks, requests = len(snap.Tasks), len(snap.Requests)
				}
			}
		}
		h := buildHealthSnapshot(r, rt, store)
		sendJSON(w, 200, map[string]any{
			"live":                          rt != nil,
			"mode":                          map[bool]string{true: "runtime", false: "demo"}[rt != nil],
			"journal":                       jmode,
			"tasks":                         tasks,
			"requests":                      requests,
			"snapshot_generation":           h.SnapshotGeneration,
			"last_probe_at":                 h.LastProbeAt,
			"binary_packaged_sha":           h.BinaryPackagedSHA,
			"binary_version_observed":       h.BinaryVersionObserved,
			"runtime_process_state":         string(h.RuntimeProcessState),
			"runtime_pid":                   h.RuntimePID,
			"runtime_port_state":            string(h.RuntimePortState),
			"runtime_auth_state":            string(h.RuntimeAuthState),
			"bridge_process_state":          string(h.BridgeProcessState),
			"bridge_port_state":             string(h.BridgePortState),
			"bridge_auth_state":             string(h.BridgeAuthState),
			"journal_state":                 h.JournalState,
			"catalog_state":                 h.CatalogState,
			"catalog_model_count":           h.CatalogModelCount,
			"eligible_model_count":          h.EligibleModelCount,
			"provider_authorization_state":  string(h.ProviderAuthorizationState),
			"last_turn_state":               h.LastTurnState,
			"last_error_code":               h.LastErrorCode,
			"last_error_stage":              h.LastErrorStage,
			"ready_for_submission":          h.ReadyForSubmission,
		})
	})'''

if old_block not in content:
    print("OLD BLOCK NOT FOUND")
    print("Looking at start:", repr(content[start:start+100]))
    sys.exit(1)

content = content.replace(old_block, new_block, 1)
with open("server.go","w") as f:
    f.write(content)
print("Replacement done")
