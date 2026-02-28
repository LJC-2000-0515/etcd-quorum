# Diff Details

Date : 2025-12-12 15:20:49

Directory /mnt/d/OpenProjects/etcd-3.6.6/server

Total : 546 files,  46048 codes, -493 comments, 7069 blanks, all 52624 lines

[Summary](results.md) / [Details](details.md) / [Diff Summary](diff.md) / Diff Details

## Files
| filename | language | code | comment | blank | total |
| :--- | :--- | ---: | ---: | ---: | ---: |
| [raft/.github/dependabot.yml](/raft/.github/dependabot.yml) | YAML | -10 | 0 | -2 | -12 |
| [raft/.github/workflows/codeql-analysis.yml](/raft/.github/workflows/codeql-analysis.yml) | YAML | -31 | -30 | -11 | -72 |
| [raft/.github/workflows/gh-workflow-approve.yaml](/raft/.github/workflows/gh-workflow-approve.yaml) | YAML | -39 | 0 | -4 | -43 |
| [raft/.github/workflows/govuln.yaml](/raft/.github/workflows/govuln.yaml) | YAML | -14 | 0 | -1 | -15 |
| [raft/.github/workflows/static-analysis.yaml](/raft/.github/workflows/static-analysis.yaml) | YAML | -21 | 0 | -1 | -22 |
| [raft/.github/workflows/test\_amd64.yaml](/raft/.github/workflows/test_amd64.yaml) | YAML | -25 | 0 | -2 | -27 |
| [raft/.github/workflows/test\_template.yaml](/raft/.github/workflows/test_template.yaml) | YAML | -47 | -1 | -2 | -50 |
| [raft/.golangci.yaml](/raft/.golangci.yaml) | YAML | -50 | -9 | -1 | -60 |
| [raft/bootstrap.go](/raft/bootstrap.go) | Go | -71 | 0 | -10 | -81 |
| [raft/confchange/confchange.go](/raft/confchange/confchange.go) | Go | -385 | 0 | -35 | -420 |
| [raft/confchange/datadriven\_test.go](/raft/confchange/datadriven_test.go) | Go | -103 | 0 | -8 | -111 |
| [raft/confchange/quick\_test.go](/raft/confchange/quick_test.go) | Go | -158 | 0 | -20 | -178 |
| [raft/confchange/restore.go](/raft/confchange/restore.go) | Go | -143 | 0 | -13 | -156 |
| [raft/confchange/restore\_test.go](/raft/confchange/restore_test.go) | Go | -119 | 0 | -20 | -139 |
| [raft/confchange/testdata/joint\_autoleave.txt](/raft/confchange/testdata/joint_autoleave.txt) | Plain Text | -26 | 0 | -4 | -30 |
| [raft/confchange/testdata/joint\_idempotency.txt](/raft/confchange/testdata/joint_idempotency.txt) | Plain Text | -20 | 0 | -4 | -24 |
| [raft/confchange/testdata/joint\_learners\_next.txt](/raft/confchange/testdata/joint_learners_next.txt) | Plain Text | -21 | 0 | -4 | -25 |
| [raft/confchange/testdata/joint\_safety.txt](/raft/confchange/testdata/joint_safety.txt) | Plain Text | -67 | 0 | -15 | -82 |
| [raft/confchange/testdata/simple\_idempotency.txt](/raft/confchange/testdata/simple_idempotency.txt) | Plain Text | -59 | 0 | -11 | -70 |
| [raft/confchange/testdata/simple\_promote\_demote.txt](/raft/confchange/testdata/simple_promote_demote.txt) | Plain Text | -53 | 0 | -8 | -61 |
| [raft/confchange/testdata/simple\_safety.txt](/raft/confchange/testdata/simple_safety.txt) | Plain Text | -54 | 0 | -11 | -65 |
| [raft/confchange/testdata/update.txt](/raft/confchange/testdata/update.txt) | Plain Text | -20 | 0 | -4 | -24 |
| [raft/confchange/testdata/zero.txt](/raft/confchange/testdata/zero.txt) | Plain Text | -6 | 0 | -1 | -7 |
| [raft/diff\_test.go](/raft/diff_test.go) | Go | -60 | 0 | -6 | -66 |
| [raft/doc.go](/raft/doc.go) | Go | -335 | 0 | -65 | -400 |
| [raft/example\_test.go](/raft/example_test.go) | Go | -40 | 0 | -8 | -48 |
| [raft/go.mod](/raft/go.mod) | Go Module File | -16 | 0 | -5 | -21 |
| [raft/go.sum](/raft/go.sum) | Go Checksum File | -49 | 0 | -1 | -50 |
| [raft/interaction\_test.go](/raft/interaction_test.go) | Go | -33 | 0 | -6 | -39 |
| [raft/log.go](/raft/log.go) | Go | -520 | 0 | -55 | -575 |
| [raft/log\_test.go](/raft/log_test.go) | Go | -972 | 0 | -78 | -1,050 |
| [raft/log\_unstable.go](/raft/log_unstable.go) | Go | -225 | 0 | -21 | -246 |
| [raft/log\_unstable\_test.go](/raft/log_unstable_test.go) | Go | -551 | 0 | -31 | -582 |
| [raft/logger.go](/raft/logger.go) | Go | -113 | 0 | -30 | -143 |
| [raft/node.go](/raft/node.go) | Go | -547 | 0 | -64 | -611 |
| [raft/node\_bench\_test.go](/raft/node_bench_test.go) | Go | -44 | 0 | -8 | -52 |
| [raft/node\_test.go](/raft/node_test.go) | Go | -942 | 0 | -119 | -1,061 |
| [raft/node\_util\_test.go](/raft/node_util_test.go) | Go | -94 | 0 | -17 | -111 |
| [raft/quorum/bench\_test.go](/raft/quorum/bench_test.go) | Go | -36 | 0 | -5 | -41 |
| [raft/quorum/datadriven\_test.go](/raft/quorum/datadriven_test.go) | Go | -235 | 0 | -13 | -248 |
| [raft/quorum/joint.go](/raft/quorum/joint.go) | Go | -71 | 0 | -10 | -81 |
| [raft/quorum/majority.go](/raft/quorum/majority.go) | Go | -189 | 0 | -21 | -210 |
| [raft/quorum/quick\_test.go](/raft/quorum/quick_test.go) | Go | -104 | 0 | -19 | -123 |
| [raft/quorum/quorum.go](/raft/quorum/quorum.go) | Go | -52 | 0 | -10 | -62 |
| [raft/quorum/quorum\_provider.go](/raft/quorum/quorum_provider.go) | Go | -36 | 0 | -10 | -46 |
| [raft/quorum/testdata/joint\_commit.txt](/raft/quorum/testdata/joint_commit.txt) | Plain Text | -417 | 0 | -65 | -482 |
| [raft/quorum/testdata/joint\_vote.txt](/raft/quorum/testdata/joint_vote.txt) | Plain Text | -123 | 0 | -43 | -166 |
| [raft/quorum/testdata/majority\_commit.txt](/raft/quorum/testdata/majority_commit.txt) | Plain Text | -128 | 0 | -26 | -154 |
| [raft/quorum/testdata/majority\_vote.txt](/raft/quorum/testdata/majority_vote.txt) | Plain Text | -69 | 0 | -29 | -98 |
| [raft/quorum/voteresult\_string.go](/raft/quorum/voteresult_string.go) | Go | -20 | 0 | -7 | -27 |
| [raft/raft.go](/raft/raft.go) | Go | -1,997 | 0 | -192 | -2,189 |
| [raft/raft\_flow\_control\_test.go](/raft/raft_flow_control_test.go) | Go | -118 | 0 | -21 | -139 |
| [raft/raft\_paper\_test.go](/raft/raft_paper_test.go) | Go | -736 | 0 | -79 | -815 |
| [raft/raft\_snap\_test.go](/raft/raft_snap_test.go) | Go | -97 | 0 | -26 | -123 |
| [raft/raft\_test.go](/raft/raft_test.go) | Go | -3,465 | 0 | -689 | -4,154 |
| [raft/raftpb/confchange.go](/raft/raftpb/confchange.go) | Go | -163 | 0 | -14 | -177 |
| [raft/raftpb/confstate.go](/raft/raftpb/confstate.go) | Go | -39 | 0 | -6 | -45 |
| [raft/raftpb/confstate\_test.go](/raft/raftpb/confstate_test.go) | Go | -52 | 0 | -7 | -59 |
| [raft/raftpb/raft.pb.go](/raft/raftpb/raft.pb.go) | Go | -2,996 | 0 | -115 | -3,111 |
| [raft/raftpb/raft.proto](/raft/raftpb/raft.proto) | Protocol Buffers | -111 | -87 | -17 | -215 |
| [raft/raftpb/raft\_test.go](/raft/raftpb/raft_test.go) | Go | -46 | 0 | -14 | -60 |
| [raft/rafttest/doc.go](/raft/rafttest/doc.go) | Go | -15 | 0 | -2 | -17 |
| [raft/rafttest/interaction\_env.go](/raft/rafttest/interaction_env.go) | Go | -92 | 0 | -16 | -108 |
| [raft/rafttest/interaction\_env\_handler.go](/raft/rafttest/interaction_env_handler.go) | Go | -234 | 0 | -8 | -242 |
| [raft/rafttest/interaction\_env\_handler\_add\_nodes.go](/raft/rafttest/interaction_env_handler_add_nodes.go) | Go | -152 | 0 | -12 | -164 |
| [raft/rafttest/interaction\_env\_handler\_campaign.go](/raft/rafttest/interaction_env_handler_campaign.go) | Go | -26 | 0 | -6 | -32 |
| [raft/rafttest/interaction\_env\_handler\_compact.go](/raft/rafttest/interaction_env_handler_compact.go) | Go | -35 | 0 | -6 | -41 |
| [raft/rafttest/interaction\_env\_handler\_deliver\_msgs.go](/raft/rafttest/interaction_env_handler_deliver_msgs.go) | Go | -96 | 0 | -9 | -105 |
| [raft/rafttest/interaction\_env\_handler\_forget\_leader.go](/raft/rafttest/interaction_env_handler_forget_leader.go) | Go | -27 | 0 | -6 | -33 |
| [raft/rafttest/interaction\_env\_handler\_log\_level.go](/raft/rafttest/interaction_env_handler_log_level.go) | Go | -31 | 0 | -6 | -37 |
| [raft/rafttest/interaction\_env\_handler\_process\_append\_thread.go](/raft/rafttest/interaction_env_handler_process_append_thread.go) | Go | -88 | 0 | -10 | -98 |
| [raft/rafttest/interaction\_env\_handler\_process\_apply\_thread.go](/raft/rafttest/interaction_env_handler_process_apply_thread.go) | Go | -101 | 0 | -11 | -112 |
| [raft/rafttest/interaction\_env\_handler\_process\_ready.go](/raft/rafttest/interaction_env_handler_process_ready.go) | Go | -73 | 0 | -10 | -83 |
| [raft/rafttest/interaction\_env\_handler\_propose.go](/raft/rafttest/interaction_env_handler_propose.go) | Go | -29 | 0 | -6 | -35 |
| [raft/rafttest/interaction\_env\_handler\_propose\_conf\_change.go](/raft/rafttest/interaction_env_handler_propose_conf_change.go) | Go | -75 | 0 | -9 | -84 |
| [raft/rafttest/interaction\_env\_handler\_raft\_log.go](/raft/rafttest/interaction_env_handler_raft_log.go) | Go | -49 | 0 | -7 | -56 |
| [raft/rafttest/interaction\_env\_handler\_raftstate.go](/raft/rafttest/interaction_env_handler_raftstate.go) | Go | -44 | 0 | -6 | -50 |
| [raft/rafttest/interaction\_env\_handler\_report\_unreachable.go](/raft/rafttest/interaction_env_handler_report_unreachable.go) | Go | -27 | 0 | -4 | -31 |
| [raft/rafttest/interaction\_env\_handler\_send\_snapshot.go](/raft/rafttest/interaction_env_handler_send_snapshot.go) | Go | -44 | 0 | -7 | -51 |
| [raft/rafttest/interaction\_env\_handler\_set\_randomized\_election\_timeout.go](/raft/rafttest/interaction_env_handler_set_randomized_election_timeout.go) | Go | -29 | 0 | -6 | -35 |
| [raft/rafttest/interaction\_env\_handler\_stabilize.go](/raft/rafttest/interaction_env_handler_stabilize.go) | Go | -123 | 0 | -10 | -133 |
| [raft/rafttest/interaction\_env\_handler\_status.go](/raft/rafttest/interaction_env_handler_status.go) | Go | -37 | 0 | -7 | -44 |
| [raft/rafttest/interaction\_env\_handler\_tick.go](/raft/rafttest/interaction_env_handler_tick.go) | Go | -33 | 0 | -7 | -40 |
| [raft/rafttest/interaction\_env\_handler\_transfer\_leadership.go](/raft/rafttest/interaction_env_handler_transfer_leadership.go) | Go | -36 | 0 | -6 | -42 |
| [raft/rafttest/interaction\_env\_logger.go](/raft/rafttest/interaction_env_logger.go) | Go | -112 | 0 | -27 | -139 |
| [raft/rafttest/network.go](/raft/rafttest/network.go) | Go | -139 | 0 | -27 | -166 |
| [raft/rafttest/network\_test.go](/raft/rafttest/network_test.go) | Go | -60 | 0 | -12 | -72 |
| [raft/rafttest/node.go](/raft/rafttest/node.go) | Go | -144 | 0 | -15 | -159 |
| [raft/rafttest/node\_bench\_test.go](/raft/rafttest/node_bench_test.go) | Go | -43 | 0 | -10 | -53 |
| [raft/rafttest/node\_test.go](/raft/rafttest/node_test.go) | Go | -136 | 0 | -35 | -171 |
| [raft/rawnode.go](/raft/rawnode.go) | Go | -518 | 0 | -45 | -563 |
| [raft/rawnode\_test.go](/raft/rawnode_test.go) | Go | -959 | 0 | -118 | -1,077 |
| [raft/read\_only.go](/raft/read_only.go) | Go | -106 | 0 | -16 | -122 |
| [raft/state\_trace.go](/raft/state_trace.go) | Go | -294 | 0 | -46 | -340 |
| [raft/state\_trace\_nop.go](/raft/state_trace_nop.go) | Go | -35 | 0 | -18 | -53 |
| [raft/status.go](/raft/status.go) | Go | -89 | 0 | -17 | -106 |
| [raft/storage.go](/raft/storage.go) | Go | -271 | 0 | -40 | -311 |
| [raft/storage\_test.go](/raft/storage_test.go) | Go | -215 | 0 | -33 | -248 |
| [raft/testdata/async\_storage\_writes.txt](/raft/testdata/async_storage_writes.txt) | Plain Text | -825 | 0 | -45 | -870 |
| [raft/testdata/async\_storage\_writes\_append\_aba\_race.txt](/raft/testdata/async_storage_writes_append_aba_race.txt) | Plain Text | -461 | 0 | -57 | -518 |
| [raft/testdata/campaign.txt](/raft/testdata/campaign.txt) | Plain Text | -115 | 0 | -4 | -119 |
| [raft/testdata/campaign\_learner\_must\_vote.txt](/raft/testdata/campaign_learner_must_vote.txt) | Plain Text | -146 | 0 | -14 | -160 |
| [raft/testdata/checkquorum.txt](/raft/testdata/checkquorum.txt) | Plain Text | -221 | 0 | -16 | -237 |
| [raft/testdata/confchange\_disable\_validation.txt](/raft/testdata/confchange_disable_validation.txt) | Plain Text | -68 | 0 | -9 | -77 |
| [raft/testdata/confchange\_v1\_add\_single.txt](/raft/testdata/confchange_v1_add_single.txt) | Plain Text | -90 | 0 | -7 | -97 |
| [raft/testdata/confchange\_v1\_remove\_leader.txt](/raft/testdata/confchange_v1_remove_leader.txt) | Plain Text | -230 | 0 | -21 | -251 |
| [raft/testdata/confchange\_v1\_remove\_leader\_stepdown.txt](/raft/testdata/confchange_v1_remove_leader_stepdown.txt) | Plain Text | -172 | 0 | -19 | -191 |
| [raft/testdata/confchange\_v2\_add\_double\_auto.txt](/raft/testdata/confchange_v2_add_double_auto.txt) | Plain Text | -384 | 0 | -21 | -405 |
| [raft/testdata/confchange\_v2\_add\_double\_implicit.txt](/raft/testdata/confchange_v2_add_double_implicit.txt) | Plain Text | -129 | 0 | -8 | -137 |
| [raft/testdata/confchange\_v2\_add\_single\_auto.txt](/raft/testdata/confchange_v2_add_single_auto.txt) | Plain Text | -91 | 0 | -7 | -98 |
| [raft/testdata/confchange\_v2\_add\_single\_explicit.txt](/raft/testdata/confchange_v2_add_single_explicit.txt) | Plain Text | -194 | 0 | -12 | -206 |
| [raft/testdata/confchange\_v2\_replace\_leader.txt](/raft/testdata/confchange_v2_replace_leader.txt) | Plain Text | -401 | 0 | -19 | -420 |
| [raft/testdata/confchange\_v2\_replace\_leader\_stepdown.txt](/raft/testdata/confchange_v2_replace_leader_stepdown.txt) | Plain Text | -175 | 0 | -18 | -193 |
| [raft/testdata/forget\_leader.txt](/raft/testdata/forget_leader.txt) | Plain Text | -164 | 0 | -29 | -193 |
| [raft/testdata/forget\_leader\_prevote\_checkquorum.txt](/raft/testdata/forget_leader_prevote_checkquorum.txt) | Plain Text | -207 | 0 | -29 | -236 |
| [raft/testdata/forget\_leader\_read\_only\_lease\_based.txt](/raft/testdata/forget_leader_read_only_lease_based.txt) | Plain Text | -24 | 0 | -7 | -31 |
| [raft/testdata/heartbeat\_resp\_recovers\_from\_probing.txt](/raft/testdata/heartbeat_resp_recovers_from_probing.txt) | Plain Text | -79 | 0 | -12 | -91 |
| [raft/testdata/lagging\_commit.txt](/raft/testdata/lagging_commit.txt) | Plain Text | -156 | 0 | -19 | -175 |
| [raft/testdata/prevote.txt](/raft/testdata/prevote.txt) | Plain Text | -249 | 0 | -17 | -266 |
| [raft/testdata/prevote\_checkquorum.txt](/raft/testdata/prevote_checkquorum.txt) | Plain Text | -327 | 0 | -19 | -346 |
| [raft/testdata/probe\_and\_replicate.txt](/raft/testdata/probe_and_replicate.txt) | Plain Text | -693 | 0 | -78 | -771 |
| [raft/testdata/replicate\_pause.txt](/raft/testdata/replicate_pause.txt) | Plain Text | -157 | 0 | -34 | -191 |
| [raft/testdata/single\_node.txt](/raft/testdata/single_node.txt) | Plain Text | -31 | 0 | -4 | -35 |
| [raft/testdata/slow\_follower\_after\_compaction.txt](/raft/testdata/slow_follower_after_compaction.txt) | Plain Text | -96 | 0 | -26 | -122 |
| [raft/testdata/snapshot\_succeed\_via\_app\_resp.txt](/raft/testdata/snapshot_succeed_via_app_resp.txt) | Plain Text | -129 | 0 | -19 | -148 |
| [raft/testdata/snapshot\_succeed\_via\_app\_resp\_behind.txt](/raft/testdata/snapshot_succeed_via_app_resp_behind.txt) | Plain Text | -141 | 0 | -27 | -168 |
| [raft/tla/MCetcdraft.cfg](/raft/tla/MCetcdraft.cfg) | tlaplus_cfg | -44 | -14 | -11 | -69 |
| [raft/tla/MCetcdraft.tla](/raft/tla/MCetcdraft.tla) | TLA+ | -56 | -47 | -17 | -120 |
| [raft/tla/Traceetcdraft.cfg](/raft/tla/Traceetcdraft.cfg) | tlaplus_cfg | -35 | -29 | -11 | -75 |
| [raft/tla/Traceetcdraft.tla](/raft/tla/Traceetcdraft.tla) | TLA+ | -349 | -53 | -77 | -479 |
| [raft/tla/etcdraft.cfg](/raft/tla/etcdraft.cfg) | tlaplus_cfg | -29 | -15 | -10 | -54 |
| [raft/tla/etcdraft.tla](/raft/tla/etcdraft.tla) | TLA+ | -547 | -264 | -116 | -927 |
| [raft/tla/example.ndjson](/raft/tla/example.ndjson) | tlaplus_ndjson | -4,888 | 0 | -1 | -4,889 |
| [raft/tools/mod/go.mod](/raft/tools/mod/go.mod) | Go Module File | -82 | 0 | -5 | -87 |
| [raft/tools/mod/go.sum](/raft/tools/mod/go.sum) | Go Checksum File | -342 | 0 | -1 | -343 |
| [raft/tools/mod/libs.go](/raft/tools/mod/libs.go) | Go | -22 | 0 | -5 | -27 |
| [raft/tools/mod/tools.go](/raft/tools/mod/tools.go) | Go | -37 | 0 | -6 | -43 |
| [raft/tracker/inflights.go](/raft/tracker/inflights.go) | Go | -127 | 0 | -17 | -144 |
| [raft/tracker/inflights\_test.go](/raft/tracker/inflights_test.go) | Go | -225 | 0 | -32 | -257 |
| [raft/tracker/progress.go](/raft/tracker/progress.go) | Go | -289 | 0 | -26 | -315 |
| [raft/tracker/progress\_test.go](/raft/tracker/progress_test.go) | Go | -197 | 0 | -15 | -212 |
| [raft/tracker/state.go](/raft/tracker/state.go) | Go | -37 | 0 | -6 | -43 |
| [raft/tracker/tracker.go](/raft/tracker/tracker.go) | Go | -256 | 0 | -26 | -282 |
| [raft/types.go](/raft/types.go) | Go | -97 | 0 | -10 | -107 |
| [raft/types\_test.go](/raft/types_test.go) | Go | -86 | 0 | -9 | -95 |
| [raft/util.go](/raft/util.go) | Go | -293 | 0 | -33 | -326 |
| [raft/util\_test.go](/raft/util_test.go) | Go | -139 | 0 | -13 | -152 |
| [server/auth/doc.go](/server/auth/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/auth/jwt.go](/server/auth/jwt.go) | Go | 156 | 0 | 22 | 178 |
| [server/auth/jwt\_test.go](/server/auth/jwt_test.go) | Go | 253 | 0 | 26 | 279 |
| [server/auth/main\_test.go](/server/auth/main_test.go) | Go | 11 | 0 | 5 | 16 |
| [server/auth/metrics.go](/server/auth/metrics.go) | Go | 39 | 0 | 6 | 45 |
| [server/auth/nop.go](/server/auth/nop.go) | Go | 31 | 0 | 7 | 38 |
| [server/auth/options.go](/server/auth/options.go) | Go | 201 | 0 | 35 | 236 |
| [server/auth/range\_perm\_cache.go](/server/auth/range_perm_cache.go) | Go | 174 | 0 | 31 | 205 |
| [server/auth/range\_perm\_cache\_test.go](/server/auth/range_perm_cache_test.go) | Go | 209 | 0 | 13 | 222 |
| [server/auth/simple\_token.go](/server/auth/simple_token.go) | Go | 226 | 0 | 32 | 258 |
| [server/auth/simple\_token\_test.go](/server/auth/simple_token_test.go) | Go | 60 | 0 | 11 | 71 |
| [server/auth/store.go](/server/auth/store.go) | Go | 998 | 0 | 233 | 1,231 |
| [server/auth/store\_mock\_test.go](/server/auth/store_mock_test.go) | Go | 106 | 0 | 32 | 138 |
| [server/auth/store\_test.go](/server/auth/store_test.go) | Go | 997 | 0 | 178 | 1,175 |
| [server/config/config.go](/server/config/config.go) | Go | 304 | 0 | 65 | 369 |
| [server/config/config\_test.go](/server/config/config_test.go) | Go | 187 | 0 | 21 | 208 |
| [server/config/v2\_deprecation.go](/server/config/v2_deprecation.go) | Go | 70 | 0 | 15 | 85 |
| [server/config/v2\_deprecation\_test.go](/server/config/v2_deprecation_test.go) | Go | 38 | 0 | 4 | 42 |
| [server/embed/auth\_test.go](/server/embed/auth_test.go) | Go | 47 | 0 | 6 | 53 |
| [server/embed/config.go](/server/embed/config.go) | Go | 1,484 | 0 | 195 | 1,679 |
| [server/embed/config\_logging.go](/server/embed/config_logging.go) | Go | 258 | 0 | 31 | 289 |
| [server/embed/config\_logging\_journal\_unix.go](/server/embed/config_logging_journal_unix.go) | Go | 29 | 0 | 7 | 36 |
| [server/embed/config\_logging\_journal\_windows.go](/server/embed/config_logging_journal_windows.go) | Go | 22 | 0 | 6 | 28 |
| [server/embed/config\_test.go](/server/embed/config_test.go) | Go | 1,060 | 0 | 63 | 1,123 |
| [server/embed/config\_tracing.go](/server/embed/config_tracing.go) | Go | 121 | 0 | 18 | 139 |
| [server/embed/config\_tracing\_test.go](/server/embed/config_tracing_test.go) | Go | 78 | 0 | 6 | 84 |
| [server/embed/doc.go](/server/embed/doc.go) | Go | 40 | 0 | 6 | 46 |
| [server/embed/etcd.go](/server/embed/etcd.go) | Go | 866 | 0 | 87 | 953 |
| [server/embed/etcd\_test.go](/server/embed/etcd_test.go) | Go | 33 | 0 | 7 | 40 |
| [server/embed/serve.go](/server/embed/serve.go) | Go | 493 | 0 | 66 | 559 |
| [server/embed/serve\_test.go](/server/embed/serve_test.go) | Go | 50 | 0 | 10 | 60 |
| [server/embed/util.go](/server/embed/util.go) | Go | 25 | 0 | 5 | 30 |
| [server/etcdmain/config.go](/server/etcdmain/config.go) | Go | 342 | 0 | 64 | 406 |
| [server/etcdmain/config\_test.go](/server/etcdmain/config_test.go) | Go | 1,557 | 0 | 153 | 1,710 |
| [server/etcdmain/doc.go](/server/etcdmain/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdmain/etcd.go](/server/etcdmain/etcd.go) | Go | 250 | 0 | 30 | 280 |
| [server/etcdmain/gateway.go](/server/etcdmain/gateway.go) | Go | 154 | 0 | 28 | 182 |
| [server/etcdmain/grpc\_proxy.go](/server/etcdmain/grpc_proxy.go) | Go | 567 | 0 | 76 | 643 |
| [server/etcdmain/help.go](/server/etcdmain/help.go) | Go | 334 | 0 | 22 | 356 |
| [server/etcdmain/main.go](/server/etcdmain/main.go) | Go | 44 | 0 | 8 | 52 |
| [server/etcdmain/util.go](/server/etcdmain/util.go) | Go | 78 | 0 | 12 | 90 |
| [server/etcdserver/adapters.go](/server/etcdserver/adapters.go) | Go | 72 | 0 | 18 | 90 |
| [server/etcdserver/api/capability.go](/server/etcdserver/api/capability.go) | Go | 82 | 0 | 15 | 97 |
| [server/etcdserver/api/cluster.go](/server/etcdserver/api/cluster.go) | Go | 34 | 0 | 5 | 39 |
| [server/etcdserver/api/doc.go](/server/etcdserver/api/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/etcdhttp/debug.go](/server/etcdserver/api/etcdhttp/debug.go) | Go | 41 | 0 | 7 | 48 |
| [server/etcdserver/api/etcdhttp/doc.go](/server/etcdserver/api/etcdhttp/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/etcdhttp/health.go](/server/etcdserver/api/etcdhttp/health.go) | Go | 402 | 0 | 46 | 448 |
| [server/etcdserver/api/etcdhttp/health\_test.go](/server/etcdserver/api/etcdhttp/health_test.go) | Go | 444 | 0 | 28 | 472 |
| [server/etcdserver/api/etcdhttp/metrics.go](/server/etcdserver/api/etcdhttp/metrics.go) | Go | 26 | 0 | 6 | 32 |
| [server/etcdserver/api/etcdhttp/peer.go](/server/etcdserver/api/etcdhttp/peer.go) | Go | 155 | 0 | 20 | 175 |
| [server/etcdserver/api/etcdhttp/peer\_test.go](/server/etcdserver/api/etcdhttp/peer_test.go) | Go | 265 | 0 | 23 | 288 |
| [server/etcdserver/api/etcdhttp/types/errors.go](/server/etcdserver/api/etcdhttp/types/errors.go) | Go | 45 | 0 | 7 | 52 |
| [server/etcdserver/api/etcdhttp/types/errors\_test.go](/server/etcdserver/api/etcdhttp/types/errors_test.go) | Go | 42 | 0 | 8 | 50 |
| [server/etcdserver/api/etcdhttp/utils.go](/server/etcdserver/api/etcdhttp/utils.go) | Go | 89 | 0 | 11 | 100 |
| [server/etcdserver/api/etcdhttp/version.go](/server/etcdserver/api/etcdhttp/version.go) | Go | 57 | 0 | 9 | 66 |
| [server/etcdserver/api/etcdhttp/version\_test.go](/server/etcdserver/api/etcdhttp/version_test.go) | Go | 64 | 0 | 6 | 70 |
| [server/etcdserver/api/membership/cluster.go](/server/etcdserver/api/membership/cluster.go) | Go | 903 | 0 | 110 | 1,013 |
| [server/etcdserver/api/membership/cluster\_opts.go](/server/etcdserver/api/membership/cluster_opts.go) | Go | 36 | 0 | 8 | 44 |
| [server/etcdserver/api/membership/cluster\_test.go](/server/etcdserver/api/membership/cluster_test.go) | Go | 1,222 | 0 | 75 | 1,297 |
| [server/etcdserver/api/membership/doc.go](/server/etcdserver/api/membership/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/membership/errors.go](/server/etcdserver/api/membership/errors.go) | Go | 30 | 0 | 6 | 36 |
| [server/etcdserver/api/membership/member.go](/server/etcdserver/api/membership/member.go) | Go | 114 | 0 | 19 | 133 |
| [server/etcdserver/api/membership/member\_test.go](/server/etcdserver/api/membership/member_test.go) | Go | 82 | 0 | 9 | 91 |
| [server/etcdserver/api/membership/membership\_test.go](/server/etcdserver/api/membership/membership_test.go) | Go | 87 | 0 | 20 | 107 |
| [server/etcdserver/api/membership/metrics.go](/server/etcdserver/api/membership/metrics.go) | Go | 53 | 0 | 6 | 59 |
| [server/etcdserver/api/membership/store.go](/server/etcdserver/api/membership/store.go) | Go | 49 | 0 | 10 | 59 |
| [server/etcdserver/api/membership/storev2.go](/server/etcdserver/api/membership/storev2.go) | Go | 232 | 0 | 27 | 259 |
| [server/etcdserver/api/membership/storev2\_test.go](/server/etcdserver/api/membership/storev2_test.go) | Go | 62 | 0 | 15 | 77 |
| [server/etcdserver/api/rafthttp/coder.go](/server/etcdserver/api/rafthttp/coder.go) | Go | 23 | 0 | 5 | 28 |
| [server/etcdserver/api/rafthttp/doc.go](/server/etcdserver/api/rafthttp/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/rafthttp/fake\_roundtripper\_test.go](/server/etcdserver/api/rafthttp/fake_roundtripper_test.go) | Go | 33 | 0 | 4 | 37 |
| [server/etcdserver/api/rafthttp/functional\_test.go](/server/etcdserver/api/rafthttp/functional_test.go) | Go | 161 | 0 | 20 | 181 |
| [server/etcdserver/api/rafthttp/http.go](/server/etcdserver/api/rafthttp/http.go) | Go | 471 | 0 | 63 | 534 |
| [server/etcdserver/api/rafthttp/http\_test.go](/server/etcdserver/api/rafthttp/http_test.go) | Go | 367 | 0 | 28 | 395 |
| [server/etcdserver/api/rafthttp/metrics.go](/server/etcdserver/api/rafthttp/metrics.go) | Go | 178 | 0 | 24 | 202 |
| [server/etcdserver/api/rafthttp/msg\_codec.go](/server/etcdserver/api/rafthttp/msg_codec.go) | Go | 59 | 0 | 10 | 69 |
| [server/etcdserver/api/rafthttp/msg\_codec\_test.go](/server/etcdserver/api/rafthttp/msg_codec_test.go) | Go | 93 | 0 | 5 | 98 |
| [server/etcdserver/api/rafthttp/msgappv2\_codec.go](/server/etcdserver/api/rafthttp/msgappv2_codec.go) | Go | 232 | 0 | 17 | 249 |
| [server/etcdserver/api/rafthttp/msgappv2\_codec\_test.go](/server/etcdserver/api/rafthttp/msgappv2_codec_test.go) | Go | 118 | 0 | 6 | 124 |
| [server/etcdserver/api/rafthttp/peer.go](/server/etcdserver/api/rafthttp/peer.go) | Go | 309 | 0 | 45 | 354 |
| [server/etcdserver/api/rafthttp/peer\_status.go](/server/etcdserver/api/rafthttp/peer_status.go) | Go | 76 | 0 | 15 | 91 |
| [server/etcdserver/api/rafthttp/peer\_test.go](/server/etcdserver/api/rafthttp/peer_test.go) | Go | 83 | 0 | 5 | 88 |
| [server/etcdserver/api/rafthttp/pipeline.go](/server/etcdserver/api/rafthttp/pipeline.go) | Go | 154 | 0 | 25 | 179 |
| [server/etcdserver/api/rafthttp/pipeline\_test.go](/server/etcdserver/api/rafthttp/pipeline_test.go) | Go | 274 | 0 | 40 | 314 |
| [server/etcdserver/api/rafthttp/probing\_status.go](/server/etcdserver/api/rafthttp/probing_status.go) | Go | 87 | 0 | 12 | 99 |
| [server/etcdserver/api/rafthttp/remote.go](/server/etcdserver/api/rafthttp/remote.go) | Go | 85 | 0 | 11 | 96 |
| [server/etcdserver/api/rafthttp/snapshot\_sender.go](/server/etcdserver/api/rafthttp/snapshot_sender.go) | Go | 171 | 0 | 29 | 200 |
| [server/etcdserver/api/rafthttp/snapshot\_test.go](/server/etcdserver/api/rafthttp/snapshot_test.go) | Go | 118 | 0 | 25 | 143 |
| [server/etcdserver/api/rafthttp/stream.go](/server/etcdserver/api/rafthttp/stream.go) | Go | 633 | 0 | 80 | 713 |
| [server/etcdserver/api/rafthttp/stream\_test.go](/server/etcdserver/api/rafthttp/stream_test.go) | Go | 412 | 0 | 45 | 457 |
| [server/etcdserver/api/rafthttp/transport.go](/server/etcdserver/api/rafthttp/transport.go) | Go | 408 | 0 | 46 | 454 |
| [server/etcdserver/api/rafthttp/transport\_bench\_test.go](/server/etcdserver/api/rafthttp/transport_bench_test.go) | Go | 101 | 0 | 16 | 117 |
| [server/etcdserver/api/rafthttp/transport\_test.go](/server/etcdserver/api/rafthttp/transport_test.go) | Go | 181 | 0 | 26 | 207 |
| [server/etcdserver/api/rafthttp/urlpick.go](/server/etcdserver/api/rafthttp/urlpick.go) | Go | 49 | 0 | 9 | 58 |
| [server/etcdserver/api/rafthttp/urlpick\_test.go](/server/etcdserver/api/rafthttp/urlpick_test.go) | Go | 62 | 0 | 12 | 74 |
| [server/etcdserver/api/rafthttp/util.go](/server/etcdserver/api/rafthttp/util.go) | Go | 187 | 0 | 19 | 206 |
| [server/etcdserver/api/rafthttp/util\_test.go](/server/etcdserver/api/rafthttp/util_test.go) | Go | 210 | 0 | 12 | 222 |
| [server/etcdserver/api/snap/db.go](/server/etcdserver/api/snap/db.go) | Go | 88 | 0 | 12 | 100 |
| [server/etcdserver/api/snap/doc.go](/server/etcdserver/api/snap/doc.go) | Go | 16 | 0 | 2 | 18 |
| [server/etcdserver/api/snap/message.go](/server/etcdserver/api/snap/message.go) | Go | 57 | 0 | 8 | 65 |
| [server/etcdserver/api/snap/metrics.go](/server/etcdserver/api/snap/metrics.go) | Go | 69 | 0 | 14 | 83 |
| [server/etcdserver/api/snap/snappb/snap.pb.go](/server/etcdserver/api/snap/snappb/snap.pb.go) | Go | 329 | 0 | 19 | 348 |
| [server/etcdserver/api/snap/snappb/snap.proto](/server/etcdserver/api/snap/snappb/snap.proto) | Protocol Buffers | 12 | 0 | 5 | 17 |
| [server/etcdserver/api/snap/snapshotter.go](/server/etcdserver/api/snap/snapshotter.go) | Go | 252 | 0 | 31 | 283 |
| [server/etcdserver/api/snap/snapshotter\_test.go](/server/etcdserver/api/snap/snapshotter_test.go) | Go | 278 | 0 | 31 | 309 |
| [server/etcdserver/api/v2discovery/discovery.go](/server/etcdserver/api/v2discovery/discovery.go) | Go | 381 | 0 | 37 | 418 |
| [server/etcdserver/api/v2discovery/discovery\_test.go](/server/etcdserver/api/v2discovery/discovery_test.go) | Go | 525 | 0 | 48 | 573 |
| [server/etcdserver/api/v2error/error.go](/server/etcdserver/api/v2error/error.go) | Go | 142 | 0 | 20 | 162 |
| [server/etcdserver/api/v2error/error\_test.go](/server/etcdserver/api/v2error/error_test.go) | Go | 42 | 0 | 8 | 50 |
| [server/etcdserver/api/v2stats/leader.go](/server/etcdserver/api/v2stats/leader.go) | Go | 114 | 0 | 22 | 136 |
| [server/etcdserver/api/v2stats/queue.go](/server/etcdserver/api/v2stats/queue.go) | Go | 89 | 0 | 21 | 110 |
| [server/etcdserver/api/v2stats/server.go](/server/etcdserver/api/v2stats/server.go) | Go | 121 | 0 | 22 | 143 |
| [server/etcdserver/api/v2store/doc.go](/server/etcdserver/api/v2store/doc.go) | Go | 16 | 0 | 2 | 18 |
| [server/etcdserver/api/v2store/event.go](/server/etcdserver/api/v2store/event.go) | Go | 62 | 0 | 10 | 72 |
| [server/etcdserver/api/v2store/event\_history.go](/server/etcdserver/api/v2store/event_history.go) | Go | 104 | 0 | 25 | 129 |
| [server/etcdserver/api/v2store/event\_queue.go](/server/etcdserver/api/v2store/event_queue.go) | Go | 30 | 0 | 5 | 35 |
| [server/etcdserver/api/v2store/event\_test.go](/server/etcdserver/api/v2store/event_test.go) | Go | 137 | 0 | 24 | 161 |
| [server/etcdserver/api/v2store/heap\_test.go](/server/etcdserver/api/v2store/heap_test.go) | Go | 75 | 0 | 17 | 92 |
| [server/etcdserver/api/v2store/metrics.go](/server/etcdserver/api/v2store/metrics.go) | Go | 122 | 0 | 20 | 142 |
| [server/etcdserver/api/v2store/node.go](/server/etcdserver/api/v2store/node.go) | Go | 326 | 0 | 70 | 396 |
| [server/etcdserver/api/v2store/node\_extern.go](/server/etcdserver/api/v2store/node_extern.go) | Go | 97 | 0 | 19 | 116 |
| [server/etcdserver/api/v2store/node\_extern\_test.go](/server/etcdserver/api/v2store/node_extern_test.go) | Go | 99 | 0 | 9 | 108 |
| [server/etcdserver/api/v2store/node\_test.go](/server/etcdserver/api/v2store/node_test.go) | Go | 205 | 0 | 42 | 247 |
| [server/etcdserver/api/v2store/stats.go](/server/etcdserver/api/v2store/stats.go) | Go | 122 | 0 | 24 | 146 |
| [server/etcdserver/api/v2store/stats\_test.go](/server/etcdserver/api/v2store/stats_test.go) | Go | 97 | 0 | 16 | 113 |
| [server/etcdserver/api/v2store/store.go](/server/etcdserver/api/v2store/store.go) | Go | 635 | 0 | 160 | 795 |
| [server/etcdserver/api/v2store/store\_bench\_test.go](/server/etcdserver/api/v2store/store_bench_test.go) | Go | 173 | 0 | 45 | 218 |
| [server/etcdserver/api/v2store/store\_ttl\_test.go](/server/etcdserver/api/v2store/store_ttl_test.go) | Go | 326 | 0 | 44 | 370 |
| [server/etcdserver/api/v2store/ttl\_key\_heap.go](/server/etcdserver/api/v2store/ttl_key_heap.go) | Go | 82 | 0 | 16 | 98 |
| [server/etcdserver/api/v2store/watcher.go](/server/etcdserver/api/v2store/watcher.go) | Go | 82 | 0 | 14 | 96 |
| [server/etcdserver/api/v2store/watcher\_hub.go](/server/etcdserver/api/v2store/watcher_hub.go) | Go | 167 | 0 | 33 | 200 |
| [server/etcdserver/api/v2store/watcher\_hub\_test.go](/server/etcdserver/api/v2store/watcher_hub_test.go) | Go | 57 | 0 | 8 | 65 |
| [server/etcdserver/api/v2store/watcher\_test.go](/server/etcdserver/api/v2store/watcher_test.go) | Go | 67 | 0 | 23 | 90 |
| [server/etcdserver/api/v3alarm/alarms.go](/server/etcdserver/api/v3alarm/alarms.go) | Go | 109 | 0 | 20 | 129 |
| [server/etcdserver/api/v3client/doc.go](/server/etcdserver/api/v3client/doc.go) | Go | 43 | 0 | 2 | 45 |
| [server/etcdserver/api/v3client/v3client.go](/server/etcdserver/api/v3client/v3client.go) | Go | 52 | 0 | 16 | 68 |
| [server/etcdserver/api/v3compactor/compactor.go](/server/etcdserver/api/v3compactor/compactor.go) | Go | 64 | 0 | 10 | 74 |
| [server/etcdserver/api/v3compactor/compactor\_test.go](/server/etcdserver/api/v3compactor/compactor_test.go) | Go | 39 | 0 | 9 | 48 |
| [server/etcdserver/api/v3compactor/doc.go](/server/etcdserver/api/v3compactor/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/v3compactor/periodic.go](/server/etcdserver/api/v3compactor/periodic.go) | Go | 183 | 0 | 26 | 209 |
| [server/etcdserver/api/v3compactor/periodic\_test.go](/server/etcdserver/api/v3compactor/periodic_test.go) | Go | 202 | 0 | 45 | 247 |
| [server/etcdserver/api/v3compactor/revision.go](/server/etcdserver/api/v3compactor/revision.go) | Go | 114 | 0 | 18 | 132 |
| [server/etcdserver/api/v3compactor/revision\_test.go](/server/etcdserver/api/v3compactor/revision_test.go) | Go | 92 | 0 | 17 | 109 |
| [server/etcdserver/api/v3discovery/discovery.go](/server/etcdserver/api/v3discovery/discovery.go) | Go | 432 | 0 | 78 | 510 |
| [server/etcdserver/api/v3discovery/discovery\_test.go](/server/etcdserver/api/v3discovery/discovery_test.go) | Go | 708 | 0 | 73 | 781 |
| [server/etcdserver/api/v3election/doc.go](/server/etcdserver/api/v3election/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/v3election/election.go](/server/etcdserver/api/v3election/election.go) | Go | 122 | 0 | 13 | 135 |
| [server/etcdserver/api/v3election/v3electionpb/gw/v3election.pb.gw.go](/server/etcdserver/api/v3election/v3electionpb/gw/v3election.pb.gw.go) | Go | 372 | 0 | 24 | 396 |
| [server/etcdserver/api/v3election/v3electionpb/v3election.pb.go](/server/etcdserver/api/v3election/v3electionpb/v3election.pb.go) | Go | 2,417 | 0 | 126 | 2,543 |
| [server/etcdserver/api/v3election/v3electionpb/v3election.proto](/server/etcdserver/api/v3election/v3electionpb/v3election.proto) | Protocol Buffers | 76 | 31 | 15 | 122 |
| [server/etcdserver/api/v3lock/doc.go](/server/etcdserver/api/v3lock/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/api/v3lock/lock.go](/server/etcdserver/api/v3lock/lock.go) | Go | 49 | 0 | 8 | 57 |
| [server/etcdserver/api/v3lock/v3lockpb/gw/v3lock.pb.gw.go](/server/etcdserver/api/v3lock/v3lockpb/gw/v3lock.pb.gw.go) | Go | 203 | 0 | 18 | 221 |
| [server/etcdserver/api/v3lock/v3lockpb/v3lock.pb.go](/server/etcdserver/api/v3lock/v3lockpb/v3lock.pb.go) | Go | 1,081 | 0 | 63 | 1,144 |
| [server/etcdserver/api/v3lock/v3lockpb/v3lock.proto](/server/etcdserver/api/v3lock/v3lockpb/v3lock.proto) | Protocol Buffers | 36 | 21 | 11 | 68 |
| [server/etcdserver/api/v3rpc/auth.go](/server/etcdserver/api/v3rpc/auth.go) | Go | 161 | 0 | 27 | 188 |
| [server/etcdserver/api/v3rpc/codec.go](/server/etcdserver/api/v3rpc/codec.go) | Go | 28 | 0 | 7 | 35 |
| [server/etcdserver/api/v3rpc/grpc.go](/server/etcdserver/api/v3rpc/grpc.go) | Go | 93 | 0 | 22 | 115 |
| [server/etcdserver/api/v3rpc/header.go](/server/etcdserver/api/v3rpc/header.go) | Go | 45 | 0 | 6 | 51 |
| [server/etcdserver/api/v3rpc/health.go](/server/etcdserver/api/v3rpc/health.go) | Go | 67 | 0 | 13 | 80 |
| [server/etcdserver/api/v3rpc/interceptor.go](/server/etcdserver/api/v3rpc/interceptor.go) | Go | 315 | 0 | 39 | 354 |
| [server/etcdserver/api/v3rpc/key.go](/server/etcdserver/api/v3rpc/key.go) | Go | 247 | 0 | 34 | 281 |
| [server/etcdserver/api/v3rpc/key\_test.go](/server/etcdserver/api/v3rpc/key_test.go) | Go | 60 | 0 | 9 | 69 |
| [server/etcdserver/api/v3rpc/lease.go](/server/etcdserver/api/v3rpc/lease.go) | Go | 141 | 0 | 17 | 158 |
| [server/etcdserver/api/v3rpc/maintenance.go](/server/etcdserver/api/v3rpc/maintenance.go) | Go | 324 | 0 | 51 | 375 |
| [server/etcdserver/api/v3rpc/member.go](/server/etcdserver/api/v3rpc/member.go) | Go | 110 | 0 | 15 | 125 |
| [server/etcdserver/api/v3rpc/metrics.go](/server/etcdserver/api/v3rpc/metrics.go) | Go | 55 | 0 | 8 | 63 |
| [server/etcdserver/api/v3rpc/quota.go](/server/etcdserver/api/v3rpc/quota.go) | Go | 82 | 0 | 14 | 96 |
| [server/etcdserver/api/v3rpc/util.go](/server/etcdserver/api/v3rpc/util.go) | Go | 135 | 0 | 17 | 152 |
| [server/etcdserver/api/v3rpc/util\_test.go](/server/etcdserver/api/v3rpc/util_test.go) | Go | 45 | 0 | 6 | 51 |
| [server/etcdserver/api/v3rpc/validationfuzz\_test.go](/server/etcdserver/api/v3rpc/validationfuzz_test.go) | Go | 158 | 0 | 25 | 183 |
| [server/etcdserver/api/v3rpc/watch.go](/server/etcdserver/api/v3rpc/watch.go) | Go | 553 | 0 | 80 | 633 |
| [server/etcdserver/api/v3rpc/watch\_test.go](/server/etcdserver/api/v3rpc/watch_test.go) | Go | 90 | 0 | 7 | 97 |
| [server/etcdserver/apply/apply.go](/server/etcdserver/apply/apply.go) | Go | 428 | 0 | 66 | 494 |
| [server/etcdserver/apply/apply\_auth.go](/server/etcdserver/apply/apply_auth.go) | Go | 176 | 0 | 26 | 202 |
| [server/etcdserver/apply/apply\_auth\_test.go](/server/etcdserver/apply/apply_auth_test.go) | Go | 771 | 0 | 57 | 828 |
| [server/etcdserver/apply/corrupt.go](/server/etcdserver/apply/corrupt.go) | Go | 44 | 0 | 12 | 56 |
| [server/etcdserver/apply/metrics.go](/server/etcdserver/apply/metrics.go) | Go | 27 | 0 | 5 | 32 |
| [server/etcdserver/apply/uber\_applier.go](/server/etcdserver/apply/uber_applier.go) | Go | 210 | 0 | 19 | 229 |
| [server/etcdserver/apply/uber\_applier\_test.go](/server/etcdserver/apply/uber_applier_test.go) | Go | 261 | 0 | 19 | 280 |
| [server/etcdserver/apply\_v2.go](/server/etcdserver/apply_v2.go) | Go | 59 | 0 | 6 | 65 |
| [server/etcdserver/bootstrap.go](/server/etcdserver/bootstrap.go) | Go | 671 | 0 | 65 | 736 |
| [server/etcdserver/bootstrap\_test.go](/server/etcdserver/bootstrap_test.go) | Go | 277 | 0 | 36 | 313 |
| [server/etcdserver/cindex/cindex.go](/server/etcdserver/cindex/cindex.go) | Go | 145 | 0 | 34 | 179 |
| [server/etcdserver/cindex/cindex\_test.go](/server/etcdserver/cindex/cindex_test.go) | Go | 133 | 0 | 15 | 148 |
| [server/etcdserver/cindex/doc.go](/server/etcdserver/cindex/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/cluster\_util.go](/server/etcdserver/cluster_util.go) | Go | 429 | 0 | 30 | 459 |
| [server/etcdserver/cluster\_util\_test.go](/server/etcdserver/cluster_util_test.go) | Go | 167 | 0 | 12 | 179 |
| [server/etcdserver/corrupt.go](/server/etcdserver/corrupt.go) | Go | 563 | 0 | 64 | 627 |
| [server/etcdserver/corrupt\_test.go](/server/etcdserver/corrupt_test.go) | Go | 555 | 0 | 26 | 581 |
| [server/etcdserver/doc.go](/server/etcdserver/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/errors/errors.go](/server/etcdserver/errors/errors.go) | Go | 49 | 0 | 6 | 55 |
| [server/etcdserver/metrics.go](/server/etcdserver/metrics.go) | Go | 216 | 0 | 9 | 225 |
| [server/etcdserver/raft.go](/server/etcdserver/raft.go) | Go | 391 | 0 | 56 | 447 |
| [server/etcdserver/raft\_test.go](/server/etcdserver/raft_test.go) | Go | 301 | 0 | 42 | 343 |
| [server/etcdserver/server.go](/server/etcdserver/server.go) | Go | 2,238 | 0 | 355 | 2,593 |
| [server/etcdserver/server\_access\_control.go](/server/etcdserver/server_access_control.go) | Go | 59 | 0 | 7 | 66 |
| [server/etcdserver/server\_access\_control\_test.go](/server/etcdserver/server_access_control_test.go) | Go | 112 | 0 | 8 | 120 |
| [server/etcdserver/server\_test.go](/server/etcdserver/server_test.go) | Go | 1,556 | 0 | 161 | 1,717 |
| [server/etcdserver/snapshot\_merge.go](/server/etcdserver/snapshot_merge.go) | Go | 73 | 0 | 11 | 84 |
| [server/etcdserver/txn/metrics.go](/server/etcdserver/txn/metrics.go) | Go | 62 | 0 | 10 | 72 |
| [server/etcdserver/txn/metrics\_test.go](/server/etcdserver/txn/metrics_test.go) | Go | 56 | 0 | 7 | 63 |
| [server/etcdserver/txn/txn.go](/server/etcdserver/txn/txn.go) | Go | 662 | 0 | 62 | 724 |
| [server/etcdserver/txn/txn\_test.go](/server/etcdserver/txn/txn_test.go) | Go | 626 | 0 | 52 | 678 |
| [server/etcdserver/txn/util.go](/server/etcdserver/txn/util.go) | Go | 97 | 0 | 11 | 108 |
| [server/etcdserver/txn/util\_bench\_test.go](/server/etcdserver/txn/util_bench_test.go) | Go | 49 | 0 | 6 | 55 |
| [server/etcdserver/txn/util\_test.go](/server/etcdserver/txn/util_test.go) | Go | 134 | 0 | 8 | 142 |
| [server/etcdserver/util.go](/server/etcdserver/util.go) | Go | 101 | 0 | 16 | 117 |
| [server/etcdserver/util\_test.go](/server/etcdserver/util_test.go) | Go | 96 | 0 | 17 | 113 |
| [server/etcdserver/v2\_server.go](/server/etcdserver/v2_server.go) | Go | 22 | 0 | 5 | 27 |
| [server/etcdserver/v3\_server.go](/server/etcdserver/v3_server.go) | Go | 936 | 0 | 119 | 1,055 |
| [server/etcdserver/version/doc.go](/server/etcdserver/version/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/etcdserver/version/downgrade.go](/server/etcdserver/version/downgrade.go) | Go | 65 | 0 | 12 | 77 |
| [server/etcdserver/version/downgrade\_test.go](/server/etcdserver/version/downgrade_test.go) | Go | 176 | 0 | 13 | 189 |
| [server/etcdserver/version/errors.go](/server/etcdserver/version/errors.go) | Go | 20 | 0 | 4 | 24 |
| [server/etcdserver/version/monitor.go](/server/etcdserver/version/monitor.go) | Go | 204 | 0 | 18 | 222 |
| [server/etcdserver/version/monitor\_test.go](/server/etcdserver/version/monitor_test.go) | Go | 422 | 0 | 32 | 454 |
| [server/etcdserver/version/version.go](/server/etcdserver/version/version.go) | Go | 72 | 0 | 10 | 82 |
| [server/etcdserver/version/version\_test.go](/server/etcdserver/version/version_test.go) | Go | 210 | 0 | 46 | 256 |
| [server/etcdserver/zap\_raft.go](/server/etcdserver/zap_raft.go) | Go | 83 | 0 | 21 | 104 |
| [server/etcdserver/zap\_raft\_test.go](/server/etcdserver/zap_raft_test.go) | Go | 80 | 0 | 11 | 91 |
| [server/features/etcd\_features.go](/server/features/etcd_features.go) | Go | 100 | 0 | 9 | 109 |
| [server/go.mod](/server/go.mod) | Go Module File | 84 | 2 | 9 | 95 |
| [server/go.sum](/server/go.sum) | Go Checksum File | 243 | 0 | 1 | 244 |
| [server/internal/clientv2/auth\_role.go](/server/internal/clientv2/auth_role.go) | Go | 208 | 0 | 29 | 237 |
| [server/internal/clientv2/auth\_user.go](/server/internal/clientv2/auth_user.go) | Go | 274 | 0 | 44 | 318 |
| [server/internal/clientv2/cancelreq.go](/server/internal/clientv2/cancelreq.go) | Go | 13 | 0 | 6 | 19 |
| [server/internal/clientv2/client.go](/server/internal/clientv2/client.go) | Go | 623 | 0 | 97 | 720 |
| [server/internal/clientv2/client\_test.go](/server/internal/clientv2/client_test.go) | Go | 899 | 0 | 138 | 1,037 |
| [server/internal/clientv2/cluster\_error.go](/server/internal/clientv2/cluster_error.go) | Go | 32 | 0 | 6 | 38 |
| [server/internal/clientv2/curl.go](/server/internal/clientv2/curl.go) | Go | 57 | 0 | 12 | 69 |
| [server/internal/clientv2/discover.go](/server/internal/clientv2/discover.go) | Go | 34 | 0 | 7 | 41 |
| [server/internal/clientv2/doc.go](/server/internal/clientv2/doc.go) | Go | 57 | 0 | 16 | 73 |
| [server/internal/clientv2/fake\_transport\_test.go](/server/internal/clientv2/fake_transport_test.go) | Go | 37 | 0 | 4 | 41 |
| [server/internal/clientv2/keys.go](/server/internal/clientv2/keys.go) | Go | 563 | 0 | 116 | 679 |
| [server/internal/clientv2/keys\_bench\_test.go](/server/internal/clientv2/keys_bench_test.go) | Go | 75 | 0 | 13 | 88 |
| [server/internal/clientv2/keys\_test.go](/server/internal/clientv2/keys_test.go) | Go | 1,296 | 0 | 135 | 1,431 |
| [server/internal/clientv2/main\_test.go](/server/internal/clientv2/main_test.go) | Go | 21 | 0 | 5 | 26 |
| [server/internal/clientv2/members.go](/server/internal/clientv2/members.go) | Go | 244 | 0 | 60 | 304 |
| [server/internal/clientv2/members\_test.go](/server/internal/clientv2/members_test.go) | Go | 525 | 0 | 70 | 595 |
| [server/internal/clientv2/util.go](/server/internal/clientv2/util.go) | Go | 41 | 0 | 8 | 49 |
| [server/lease/doc.go](/server/lease/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/lease/lease.go](/server/lease/lease.go) | Go | 116 | 0 | 20 | 136 |
| [server/lease/lease\_queue.go](/server/lease/lease_queue.go) | Go | 92 | 0 | 17 | 109 |
| [server/lease/lease\_queue\_test.go](/server/lease/lease_queue_test.go) | Go | 73 | 0 | 11 | 84 |
| [server/lease/leasehttp/doc.go](/server/lease/leasehttp/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/lease/leasehttp/http.go](/server/lease/leasehttp/http.go) | Go | 239 | 0 | 31 | 270 |
| [server/lease/leasehttp/http\_test.go](/server/lease/leasehttp/http_test.go) | Go | 107 | 0 | 20 | 127 |
| [server/lease/leasepb/lease.pb.go](/server/lease/leasepb/lease.pb.go) | Go | 701 | 0 | 35 | 736 |
| [server/lease/leasepb/lease.proto](/server/lease/leasepb/lease.proto) | Protocol Buffers | 21 | 0 | 7 | 28 |
| [server/lease/lessor.go](/server/lease/lessor.go) | Go | 730 | 0 | 158 | 888 |
| [server/lease/lessor\_bench\_test.go](/server/lease/lessor_bench_test.go) | Go | 180 | 0 | 34 | 214 |
| [server/lease/lessor\_test.go](/server/lease/lessor_test.go) | Go | 617 | 0 | 101 | 718 |
| [server/lease/metrics.go](/server/lease/metrics.go) | Go | 53 | 0 | 8 | 61 |
| [server/main.go](/server/main.go) | Go | 28 | 0 | 5 | 33 |
| [server/mock/mockstorage/doc.go](/server/mock/mockstorage/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/mock/mockstorage/storage\_recorder.go](/server/mock/mockstorage/storage_recorder.go) | Go | 52 | 0 | 12 | 64 |
| [server/mock/mockstore/doc.go](/server/mock/mockstore/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/mock/mockstore/store\_recorder.go](/server/mock/mockstore/store_recorder.go) | Go | 145 | 0 | 28 | 173 |
| [server/mock/mockwait/doc.go](/server/mock/mockwait/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/mock/mockwait/wait\_recorder.go](/server/mock/mockwait/wait_recorder.go) | Go | 40 | 0 | 9 | 49 |
| [server/proxy/grpcproxy/adapter/auth\_client\_adapter.go](/server/proxy/grpcproxy/adapter/auth_client_adapter.go) | Go | 74 | 0 | 24 | 98 |
| [server/proxy/grpcproxy/adapter/chan\_stream.go](/server/proxy/grpcproxy/adapter/chan_stream.go) | Go | 146 | 0 | 21 | 167 |
| [server/proxy/grpcproxy/adapter/cluster\_client\_adapter.go](/server/proxy/grpcproxy/adapter/cluster_client_adapter.go) | Go | 38 | 0 | 12 | 50 |
| [server/proxy/grpcproxy/adapter/doc.go](/server/proxy/grpcproxy/adapter/doc.go) | Go | 16 | 0 | 2 | 18 |
| [server/proxy/grpcproxy/adapter/election\_client\_adapter.go](/server/proxy/grpcproxy/adapter/election_client_adapter.go) | Go | 65 | 0 | 18 | 83 |
| [server/proxy/grpcproxy/adapter/kv\_client\_adapter.go](/server/proxy/grpcproxy/adapter/kv_client_adapter.go) | Go | 38 | 0 | 12 | 50 |
| [server/proxy/grpcproxy/adapter/lease\_client\_adapter.go](/server/proxy/grpcproxy/adapter/lease_client_adapter.go) | Go | 67 | 0 | 18 | 85 |
| [server/proxy/grpcproxy/adapter/lock\_client\_adapter.go](/server/proxy/grpcproxy/adapter/lock_client_adapter.go) | Go | 29 | 0 | 9 | 38 |
| [server/proxy/grpcproxy/adapter/maintenance\_client\_adapter.go](/server/proxy/grpcproxy/adapter/maintenance_client_adapter.go) | Go | 74 | 0 | 21 | 95 |
| [server/proxy/grpcproxy/adapter/watch\_client\_adapter.go](/server/proxy/grpcproxy/adapter/watch_client_adapter.go) | Go | 55 | 0 | 15 | 70 |
| [server/proxy/grpcproxy/auth.go](/server/proxy/grpcproxy/auth.go) | Go | 76 | 0 | 23 | 99 |
| [server/proxy/grpcproxy/cache/store.go](/server/proxy/grpcproxy/cache/store.go) | Go | 145 | 0 | 29 | 174 |
| [server/proxy/grpcproxy/cluster.go](/server/proxy/grpcproxy/cluster.go) | Go | 158 | 0 | 24 | 182 |
| [server/proxy/grpcproxy/doc.go](/server/proxy/grpcproxy/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/proxy/grpcproxy/election.go](/server/proxy/grpcproxy/election.go) | Go | 54 | 0 | 11 | 65 |
| [server/proxy/grpcproxy/health.go](/server/proxy/grpcproxy/health.go) | Go | 74 | 0 | 9 | 83 |
| [server/proxy/grpcproxy/kv.go](/server/proxy/grpcproxy/kv.go) | Go | 204 | 0 | 30 | 234 |
| [server/proxy/grpcproxy/leader.go](/server/proxy/grpcproxy/leader.go) | Go | 99 | 0 | 15 | 114 |
| [server/proxy/grpcproxy/lease.go](/server/proxy/grpcproxy/lease.go) | Go | 350 | 0 | 36 | 386 |
| [server/proxy/grpcproxy/lock.go](/server/proxy/grpcproxy/lock.go) | Go | 31 | 0 | 8 | 39 |
| [server/proxy/grpcproxy/maintenance.go](/server/proxy/grpcproxy/maintenance.go) | Go | 72 | 0 | 17 | 89 |
| [server/proxy/grpcproxy/metrics.go](/server/proxy/grpcproxy/metrics.go) | Go | 111 | 0 | 12 | 123 |
| [server/proxy/grpcproxy/register.go](/server/proxy/grpcproxy/register.go) | Go | 88 | 0 | 17 | 105 |
| [server/proxy/grpcproxy/util.go](/server/proxy/grpcproxy/util.go) | Go | 64 | 0 | 12 | 76 |
| [server/proxy/grpcproxy/watch.go](/server/proxy/grpcproxy/watch.go) | Go | 287 | 0 | 38 | 325 |
| [server/proxy/grpcproxy/watch\_broadcast.go](/server/proxy/grpcproxy/watch_broadcast.go) | Go | 147 | 0 | 21 | 168 |
| [server/proxy/grpcproxy/watch\_broadcasts.go](/server/proxy/grpcproxy/watch_broadcasts.go) | Go | 122 | 0 | 14 | 136 |
| [server/proxy/grpcproxy/watch\_ranges.go](/server/proxy/grpcproxy/watch_ranges.go) | Go | 60 | 0 | 10 | 70 |
| [server/proxy/grpcproxy/watcher.go](/server/proxy/grpcproxy/watcher.go) | Go | 111 | 0 | 19 | 130 |
| [server/proxy/tcpproxy/doc.go](/server/proxy/tcpproxy/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/proxy/tcpproxy/userspace.go](/server/proxy/tcpproxy/userspace.go) | Go | 206 | 0 | 24 | 230 |
| [server/proxy/tcpproxy/userspace\_test.go](/server/proxy/tcpproxy/userspace_test.go) | Go | 112 | 0 | 20 | 132 |
| [server/storage/backend.go](/server/storage/backend.go) | Go | 101 | 0 | 14 | 115 |
| [server/storage/backend/backend.go](/server/storage/backend/backend.go) | Go | 617 | 0 | 108 | 725 |
| [server/storage/backend/backend\_bench\_test.go](/server/storage/backend/backend_bench_test.go) | Go | 46 | 0 | 10 | 56 |
| [server/storage/backend/backend\_test.go](/server/storage/backend/backend_test.go) | Go | 301 | 0 | 51 | 352 |
| [server/storage/backend/batch\_tx.go](/server/storage/backend/batch_tx.go) | Go | 356 | 0 | 51 | 407 |
| [server/storage/backend/batch\_tx\_test.go](/server/storage/backend/batch_tx_test.go) | Go | 395 | 0 | 82 | 477 |
| [server/storage/backend/config\_default.go](/server/storage/backend/config_default.go) | Go | 18 | 0 | 6 | 24 |
| [server/storage/backend/config\_linux.go](/server/storage/backend/config_linux.go) | Go | 29 | 0 | 6 | 35 |
| [server/storage/backend/config\_windows.go](/server/storage/backend/config_windows.go) | Go | 20 | 0 | 7 | 27 |
| [server/storage/backend/doc.go](/server/storage/backend/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/storage/backend/export\_test.go](/server/storage/backend/export_test.go) | Go | 24 | 0 | 6 | 30 |
| [server/storage/backend/hooks.go](/server/storage/backend/hooks.go) | Go | 30 | 0 | 7 | 37 |
| [server/storage/backend/hooks\_test.go](/server/storage/backend/hooks_test.go) | Go | 112 | 0 | 28 | 140 |
| [server/storage/backend/metrics.go](/server/storage/backend/metrics.go) | Go | 87 | 0 | 17 | 104 |
| [server/storage/backend/read\_tx.go](/server/storage/backend/read_tx.go) | Go | 131 | 0 | 21 | 152 |
| [server/storage/backend/testing/betesting.go](/server/storage/backend/testing/betesting.go) | Go | 45 | 0 | 9 | 54 |
| [server/storage/backend/tx\_buffer.go](/server/storage/backend/tx_buffer.go) | Go | 231 | 0 | 28 | 259 |
| [server/storage/backend/tx\_buffer\_test.go](/server/storage/backend/tx_buffer_test.go) | Go | 135 | 0 | 8 | 143 |
| [server/storage/backend/verify.go](/server/storage/backend/verify.go) | Go | 102 | 0 | 16 | 118 |
| [server/storage/backend/verify\_test.go](/server/storage/backend/verify_test.go) | Go | 99 | 0 | 9 | 108 |
| [server/storage/datadir/datadir.go](/server/storage/datadir/datadir.go) | Go | 41 | 0 | 9 | 50 |
| [server/storage/datadir/datadir\_test.go](/server/storage/datadir/datadir_test.go) | Go | 39 | 0 | 10 | 49 |
| [server/storage/datadir/doc.go](/server/storage/datadir/doc.go) | Go | 15 | 0 | 3 | 18 |
| [server/storage/hooks.go](/server/storage/hooks.go) | Go | 51 | 0 | 10 | 61 |
| [server/storage/metrics.go](/server/storage/metrics.go) | Go | 26 | 0 | 5 | 31 |
| [server/storage/mvcc/doc.go](/server/storage/mvcc/doc.go) | Go | 15 | 0 | 2 | 17 |
| [server/storage/mvcc/hash.go](/server/storage/mvcc/hash.go) | Go | 153 | 0 | 28 | 181 |
| [server/storage/mvcc/hash\_test.go](/server/storage/mvcc/hash_test.go) | Go | 210 | 0 | 25 | 235 |
| [server/storage/mvcc/index.go](/server/storage/mvcc/index.go) | Go | 220 | 0 | 34 | 254 |
| [server/storage/mvcc/index\_bench\_test.go](/server/storage/mvcc/index_bench_test.go) | Go | 59 | 0 | 11 | 70 |
| [server/storage/mvcc/index\_test.go](/server/storage/mvcc/index_test.go) | Go | 651 | 0 | 30 | 681 |
| [server/storage/mvcc/key\_index.go](/server/storage/mvcc/key_index.go) | Go | 351 | 0 | 39 | 390 |
| [server/storage/mvcc/key\_index\_test.go](/server/storage/mvcc/key_index_test.go) | Go | 737 | 0 | 61 | 798 |
| [server/storage/mvcc/kv.go](/server/storage/mvcc/kv.go) | Go | 121 | 0 | 27 | 148 |
| [server/storage/mvcc/kv\_test.go](/server/storage/mvcc/kv_test.go) | Go | 790 | 0 | 105 | 895 |
| [server/storage/mvcc/kv\_view.go](/server/storage/mvcc/kv_view.go) | Go | 46 | 0 | 11 | 57 |
| [server/storage/mvcc/kvstore.go](/server/storage/mvcc/kvstore.go) | Go | 471 | 0 | 74 | 545 |
| [server/storage/mvcc/kvstore\_bench\_test.go](/server/storage/mvcc/kvstore_bench_test.go) | Go | 143 | 0 | 30 | 173 |
| [server/storage/mvcc/kvstore\_compaction.go](/server/storage/mvcc/kvstore_compaction.go) | Go | 85 | 0 | 14 | 99 |
| [server/storage/mvcc/kvstore\_compaction\_test.go](/server/storage/mvcc/kvstore_compaction_test.go) | Go | 133 | 0 | 18 | 151 |
| [server/storage/mvcc/kvstore\_test.go](/server/storage/mvcc/kvstore_test.go) | Go | 976 | 0 | 126 | 1,102 |
| [server/storage/mvcc/kvstore\_txn.go](/server/storage/mvcc/kvstore_txn.go) | Go | 283 | 0 | 39 | 322 |
| [server/storage/mvcc/metrics.go](/server/storage/mvcc/metrics.go) | Go | 287 | 0 | 35 | 322 |
| [server/storage/mvcc/metrics\_txn.go](/server/storage/mvcc/metrics_txn.go) | Go | 58 | 0 | 14 | 72 |
| [server/storage/mvcc/revision.go](/server/storage/mvcc/revision.go) | Go | 112 | 0 | 15 | 127 |
| [server/storage/mvcc/store.go](/server/storage/mvcc/store.go) | Go | 52 | 0 | 9 | 61 |
| [server/storage/mvcc/store\_test.go](/server/storage/mvcc/store_test.go) | Go | 99 | 0 | 9 | 108 |
| [server/storage/mvcc/testutil/hash.go](/server/storage/mvcc/testutil/hash.go) | Go | 134 | 0 | 16 | 150 |
| [server/storage/mvcc/watchable\_store.go](/server/storage/mvcc/watchable_store.go) | Go | 556 | 0 | 84 | 640 |
| [server/storage/mvcc/watchable\_store\_bench\_test.go](/server/storage/mvcc/watchable_store_bench_test.go) | Go | 164 | 0 | 37 | 201 |
| [server/storage/mvcc/watchable\_store\_test.go](/server/storage/mvcc/watchable_store_test.go) | Go | 852 | 0 | 130 | 982 |
| [server/storage/mvcc/watchable\_store\_txn.go](/server/storage/mvcc/watchable_store_txn.go) | Go | 49 | 0 | 8 | 57 |
| [server/storage/mvcc/watcher.go](/server/storage/mvcc/watcher.go) | Go | 169 | 0 | 35 | 204 |
| [server/storage/mvcc/watcher\_bench\_test.go](/server/storage/mvcc/watcher_bench_test.go) | Go | 33 | 0 | 9 | 42 |
| [server/storage/mvcc/watcher\_group.go](/server/storage/mvcc/watcher_group.go) | Go | 254 | 0 | 38 | 292 |
| [server/storage/mvcc/watcher\_test.go](/server/storage/mvcc/watcher_test.go) | Go | 379 | 0 | 77 | 456 |
| [server/storage/quota.go](/server/storage/quota.go) | Go | 155 | 0 | 22 | 177 |
| [server/storage/schema/actions.go](/server/storage/schema/actions.go) | Go | 81 | 0 | 13 | 94 |
| [server/storage/schema/actions\_test.go](/server/storage/schema/actions_test.go) | Go | 153 | 0 | 17 | 170 |
| [server/storage/schema/alarm.go](/server/storage/schema/alarm.go) | Go | 89 | 0 | 17 | 106 |
| [server/storage/schema/auth.go](/server/storage/schema/auth.go) | Go | 124 | 0 | 29 | 153 |
| [server/storage/schema/auth\_roles.go](/server/storage/schema/auth_roles.go) | Go | 88 | 0 | 18 | 106 |
| [server/storage/schema/auth\_roles\_test.go](/server/storage/schema/auth_roles_test.go) | Go | 216 | 0 | 15 | 231 |
| [server/storage/schema/auth\_test.go](/server/storage/schema/auth_test.go) | Go | 119 | 0 | 13 | 132 |
| [server/storage/schema/auth\_users.go](/server/storage/schema/auth_users.go) | Go | 93 | 0 | 16 | 109 |
| [server/storage/schema/auth\_users\_test.go](/server/storage/schema/auth_users_test.go) | Go | 192 | 0 | 15 | 207 |
| [server/storage/schema/bucket.go](/server/storage/schema/bucket.go) | Go | 82 | 0 | 19 | 101 |
| [server/storage/schema/changes.go](/server/storage/schema/changes.go) | Go | 43 | 0 | 8 | 51 |
| [server/storage/schema/changes\_test.go](/server/storage/schema/changes_test.go) | Go | 55 | 0 | 7 | 62 |
| [server/storage/schema/cindex.go](/server/storage/schema/cindex.go) | Go | 83 | 0 | 13 | 96 |
| [server/storage/schema/confstate.go](/server/storage/schema/confstate.go) | Go | 51 | 0 | 9 | 60 |
| [server/storage/schema/confstate\_test.go](/server/storage/schema/confstate_test.go) | Go | 64 | 0 | 15 | 79 |
| [server/storage/schema/lease.go](/server/storage/schema/lease.go) | Go | 73 | 0 | 12 | 85 |
| [server/storage/schema/lease\_test.go](/server/storage/schema/lease_test.go) | Go | 100 | 0 | 10 | 110 |
| [server/storage/schema/membership.go](/server/storage/schema/membership.go) | Go | 226 | 0 | 29 | 255 |
| [server/storage/schema/migration.go](/server/storage/schema/migration.go) | Go | 95 | 0 | 14 | 109 |
| [server/storage/schema/migration\_test.go](/server/storage/schema/migration_test.go) | Go | 206 | 0 | 25 | 231 |
| [server/storage/schema/schema.go](/server/storage/schema/schema.go) | Go | 123 | 0 | 16 | 139 |
| [server/storage/schema/schema\_test.go](/server/storage/schema/schema_test.go) | Go | 305 | 0 | 17 | 322 |
| [server/storage/schema/version.go](/server/storage/schema/version.go) | Go | 59 | 0 | 9 | 68 |
| [server/storage/schema/version\_test.go](/server/storage/schema/version_test.go) | Go | 121 | 0 | 11 | 132 |
| [server/storage/storage.go](/server/storage/storage.go) | Go | 119 | 0 | 17 | 136 |
| [server/storage/util.go](/server/storage/util.go) | Go | 151 | 0 | 13 | 164 |
| [server/storage/wal/decoder.go](/server/storage/wal/decoder.go) | Go | 201 | 0 | 29 | 230 |
| [server/storage/wal/doc.go](/server/storage/wal/doc.go) | Go | 57 | 0 | 18 | 75 |
| [server/storage/wal/encoder.go](/server/storage/wal/encoder.go) | Go | 114 | 0 | 20 | 134 |
| [server/storage/wal/file\_pipeline.go](/server/storage/wal/file_pipeline.go) | Go | 94 | 0 | 13 | 107 |
| [server/storage/wal/file\_pipeline\_test.go](/server/storage/wal/file_pipeline_test.go) | Go | 38 | 0 | 10 | 48 |
| [server/storage/wal/metrics.go](/server/storage/wal/metrics.go) | Go | 44 | 0 | 9 | 53 |
| [server/storage/wal/record\_test.go](/server/storage/wal/record_test.go) | Go | 98 | 0 | 10 | 108 |
| [server/storage/wal/repair.go](/server/storage/wal/repair.go) | Go | 101 | 0 | 17 | 118 |
| [server/storage/wal/repair\_test.go](/server/storage/wal/repair_test.go) | Go | 180 | 0 | 31 | 211 |
| [server/storage/wal/testing/waltesting.go](/server/storage/wal/testing/waltesting.go) | Go | 84 | 0 | 9 | 93 |
| [server/storage/wal/util.go](/server/storage/wal/util.go) | Go | 100 | 0 | 13 | 113 |
| [server/storage/wal/version.go](/server/storage/wal/version.go) | Go | 265 | 0 | 24 | 289 |
| [server/storage/wal/version\_test.go](/server/storage/wal/version_test.go) | Go | 288 | 0 | 14 | 302 |
| [server/storage/wal/wal.go](/server/storage/wal/wal.go) | Go | 919 | 0 | 131 | 1,050 |
| [server/storage/wal/wal\_bench\_test.go](/server/storage/wal/wal_bench_test.go) | Go | 54 | 0 | 10 | 64 |
| [server/storage/wal/wal\_test.go](/server/storage/wal/wal_test.go) | Go | 1,065 | 0 | 118 | 1,183 |
| [server/storage/wal/walpb/record.go](/server/storage/wal/walpb/record.go) | Go | 36 | 0 | 6 | 42 |
| [server/storage/wal/walpb/record.pb.go](/server/storage/wal/walpb/record.pb.go) | Go | 585 | 0 | 27 | 612 |
| [server/storage/wal/walpb/record.proto](/server/storage/wal/walpb/record.proto) | Protocol Buffers | 19 | 2 | 6 | 27 |
| [server/storage/wal/walpb/record\_test.go](/server/storage/wal/walpb/record_test.go) | Go | 45 | 0 | 7 | 52 |
| [server/verify/doc.go](/server/verify/doc.go) | Go | 18 | 0 | 3 | 21 |
| [server/verify/verify.go](/server/verify/verify.go) | Go | 125 | 0 | 24 | 149 |

[Summary](results.md) / [Details](details.md) / [Diff Summary](diff.md) / Diff Details