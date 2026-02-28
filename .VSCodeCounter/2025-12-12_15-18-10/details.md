# Details

Date : 2025-12-12 15:18:10

Directory /mnt/d/OpenProjects/etcd-3.6.6/raft

Total : 147 files,  36332 codes, 549 comments, 3824 blanks, all 40705 lines

[Summary](results.md) / Details / [Diff Summary](diff.md) / [Diff Details](diff-details.md)

## Files
| filename | language | code | comment | blank | total |
| :--- | :--- | ---: | ---: | ---: | ---: |
| [raft/.github/dependabot.yml](/raft/.github/dependabot.yml) | YAML | 10 | 0 | 2 | 12 |
| [raft/.github/workflows/codeql-analysis.yml](/raft/.github/workflows/codeql-analysis.yml) | YAML | 31 | 30 | 11 | 72 |
| [raft/.github/workflows/gh-workflow-approve.yaml](/raft/.github/workflows/gh-workflow-approve.yaml) | YAML | 39 | 0 | 4 | 43 |
| [raft/.github/workflows/govuln.yaml](/raft/.github/workflows/govuln.yaml) | YAML | 14 | 0 | 1 | 15 |
| [raft/.github/workflows/static-analysis.yaml](/raft/.github/workflows/static-analysis.yaml) | YAML | 21 | 0 | 1 | 22 |
| [raft/.github/workflows/test\_amd64.yaml](/raft/.github/workflows/test_amd64.yaml) | YAML | 25 | 0 | 2 | 27 |
| [raft/.github/workflows/test\_template.yaml](/raft/.github/workflows/test_template.yaml) | YAML | 47 | 1 | 2 | 50 |
| [raft/.golangci.yaml](/raft/.golangci.yaml) | YAML | 50 | 9 | 1 | 60 |
| [raft/bootstrap.go](/raft/bootstrap.go) | Go | 71 | 0 | 10 | 81 |
| [raft/confchange/confchange.go](/raft/confchange/confchange.go) | Go | 385 | 0 | 35 | 420 |
| [raft/confchange/datadriven\_test.go](/raft/confchange/datadriven_test.go) | Go | 103 | 0 | 8 | 111 |
| [raft/confchange/quick\_test.go](/raft/confchange/quick_test.go) | Go | 158 | 0 | 20 | 178 |
| [raft/confchange/restore.go](/raft/confchange/restore.go) | Go | 143 | 0 | 13 | 156 |
| [raft/confchange/restore\_test.go](/raft/confchange/restore_test.go) | Go | 119 | 0 | 20 | 139 |
| [raft/confchange/testdata/joint\_autoleave.txt](/raft/confchange/testdata/joint_autoleave.txt) | Plain Text | 26 | 0 | 4 | 30 |
| [raft/confchange/testdata/joint\_idempotency.txt](/raft/confchange/testdata/joint_idempotency.txt) | Plain Text | 20 | 0 | 4 | 24 |
| [raft/confchange/testdata/joint\_learners\_next.txt](/raft/confchange/testdata/joint_learners_next.txt) | Plain Text | 21 | 0 | 4 | 25 |
| [raft/confchange/testdata/joint\_safety.txt](/raft/confchange/testdata/joint_safety.txt) | Plain Text | 67 | 0 | 15 | 82 |
| [raft/confchange/testdata/simple\_idempotency.txt](/raft/confchange/testdata/simple_idempotency.txt) | Plain Text | 59 | 0 | 11 | 70 |
| [raft/confchange/testdata/simple\_promote\_demote.txt](/raft/confchange/testdata/simple_promote_demote.txt) | Plain Text | 53 | 0 | 8 | 61 |
| [raft/confchange/testdata/simple\_safety.txt](/raft/confchange/testdata/simple_safety.txt) | Plain Text | 54 | 0 | 11 | 65 |
| [raft/confchange/testdata/update.txt](/raft/confchange/testdata/update.txt) | Plain Text | 20 | 0 | 4 | 24 |
| [raft/confchange/testdata/zero.txt](/raft/confchange/testdata/zero.txt) | Plain Text | 6 | 0 | 1 | 7 |
| [raft/diff\_test.go](/raft/diff_test.go) | Go | 60 | 0 | 6 | 66 |
| [raft/doc.go](/raft/doc.go) | Go | 335 | 0 | 65 | 400 |
| [raft/example\_test.go](/raft/example_test.go) | Go | 40 | 0 | 8 | 48 |
| [raft/go.mod](/raft/go.mod) | Go Module File | 16 | 0 | 5 | 21 |
| [raft/go.sum](/raft/go.sum) | Go Checksum File | 49 | 0 | 1 | 50 |
| [raft/interaction\_test.go](/raft/interaction_test.go) | Go | 33 | 0 | 6 | 39 |
| [raft/log.go](/raft/log.go) | Go | 520 | 0 | 55 | 575 |
| [raft/log\_test.go](/raft/log_test.go) | Go | 972 | 0 | 78 | 1,050 |
| [raft/log\_unstable.go](/raft/log_unstable.go) | Go | 225 | 0 | 21 | 246 |
| [raft/log\_unstable\_test.go](/raft/log_unstable_test.go) | Go | 551 | 0 | 31 | 582 |
| [raft/logger.go](/raft/logger.go) | Go | 113 | 0 | 30 | 143 |
| [raft/node.go](/raft/node.go) | Go | 547 | 0 | 64 | 611 |
| [raft/node\_bench\_test.go](/raft/node_bench_test.go) | Go | 44 | 0 | 8 | 52 |
| [raft/node\_test.go](/raft/node_test.go) | Go | 942 | 0 | 119 | 1,061 |
| [raft/node\_util\_test.go](/raft/node_util_test.go) | Go | 94 | 0 | 17 | 111 |
| [raft/quorum/bench\_test.go](/raft/quorum/bench_test.go) | Go | 36 | 0 | 5 | 41 |
| [raft/quorum/datadriven\_test.go](/raft/quorum/datadriven_test.go) | Go | 235 | 0 | 13 | 248 |
| [raft/quorum/joint.go](/raft/quorum/joint.go) | Go | 71 | 0 | 10 | 81 |
| [raft/quorum/majority.go](/raft/quorum/majority.go) | Go | 189 | 0 | 21 | 210 |
| [raft/quorum/quick\_test.go](/raft/quorum/quick_test.go) | Go | 104 | 0 | 19 | 123 |
| [raft/quorum/quorum.go](/raft/quorum/quorum.go) | Go | 52 | 0 | 10 | 62 |
| [raft/quorum/quorum\_provider.go](/raft/quorum/quorum_provider.go) | Go | 36 | 0 | 10 | 46 |
| [raft/quorum/testdata/joint\_commit.txt](/raft/quorum/testdata/joint_commit.txt) | Plain Text | 417 | 0 | 65 | 482 |
| [raft/quorum/testdata/joint\_vote.txt](/raft/quorum/testdata/joint_vote.txt) | Plain Text | 123 | 0 | 43 | 166 |
| [raft/quorum/testdata/majority\_commit.txt](/raft/quorum/testdata/majority_commit.txt) | Plain Text | 128 | 0 | 26 | 154 |
| [raft/quorum/testdata/majority\_vote.txt](/raft/quorum/testdata/majority_vote.txt) | Plain Text | 69 | 0 | 29 | 98 |
| [raft/quorum/voteresult\_string.go](/raft/quorum/voteresult_string.go) | Go | 20 | 0 | 7 | 27 |
| [raft/raft.go](/raft/raft.go) | Go | 1,997 | 0 | 192 | 2,189 |
| [raft/raft\_flow\_control\_test.go](/raft/raft_flow_control_test.go) | Go | 118 | 0 | 21 | 139 |
| [raft/raft\_paper\_test.go](/raft/raft_paper_test.go) | Go | 736 | 0 | 79 | 815 |
| [raft/raft\_snap\_test.go](/raft/raft_snap_test.go) | Go | 97 | 0 | 26 | 123 |
| [raft/raft\_test.go](/raft/raft_test.go) | Go | 3,465 | 0 | 689 | 4,154 |
| [raft/raftpb/confchange.go](/raft/raftpb/confchange.go) | Go | 163 | 0 | 14 | 177 |
| [raft/raftpb/confstate.go](/raft/raftpb/confstate.go) | Go | 39 | 0 | 6 | 45 |
| [raft/raftpb/confstate\_test.go](/raft/raftpb/confstate_test.go) | Go | 52 | 0 | 7 | 59 |
| [raft/raftpb/raft.pb.go](/raft/raftpb/raft.pb.go) | Go | 2,996 | 0 | 115 | 3,111 |
| [raft/raftpb/raft.proto](/raft/raftpb/raft.proto) | Protocol Buffers | 111 | 87 | 17 | 215 |
| [raft/raftpb/raft\_test.go](/raft/raftpb/raft_test.go) | Go | 46 | 0 | 14 | 60 |
| [raft/rafttest/doc.go](/raft/rafttest/doc.go) | Go | 15 | 0 | 2 | 17 |
| [raft/rafttest/interaction\_env.go](/raft/rafttest/interaction_env.go) | Go | 92 | 0 | 16 | 108 |
| [raft/rafttest/interaction\_env\_handler.go](/raft/rafttest/interaction_env_handler.go) | Go | 234 | 0 | 8 | 242 |
| [raft/rafttest/interaction\_env\_handler\_add\_nodes.go](/raft/rafttest/interaction_env_handler_add_nodes.go) | Go | 152 | 0 | 12 | 164 |
| [raft/rafttest/interaction\_env\_handler\_campaign.go](/raft/rafttest/interaction_env_handler_campaign.go) | Go | 26 | 0 | 6 | 32 |
| [raft/rafttest/interaction\_env\_handler\_compact.go](/raft/rafttest/interaction_env_handler_compact.go) | Go | 35 | 0 | 6 | 41 |
| [raft/rafttest/interaction\_env\_handler\_deliver\_msgs.go](/raft/rafttest/interaction_env_handler_deliver_msgs.go) | Go | 96 | 0 | 9 | 105 |
| [raft/rafttest/interaction\_env\_handler\_forget\_leader.go](/raft/rafttest/interaction_env_handler_forget_leader.go) | Go | 27 | 0 | 6 | 33 |
| [raft/rafttest/interaction\_env\_handler\_log\_level.go](/raft/rafttest/interaction_env_handler_log_level.go) | Go | 31 | 0 | 6 | 37 |
| [raft/rafttest/interaction\_env\_handler\_process\_append\_thread.go](/raft/rafttest/interaction_env_handler_process_append_thread.go) | Go | 88 | 0 | 10 | 98 |
| [raft/rafttest/interaction\_env\_handler\_process\_apply\_thread.go](/raft/rafttest/interaction_env_handler_process_apply_thread.go) | Go | 101 | 0 | 11 | 112 |
| [raft/rafttest/interaction\_env\_handler\_process\_ready.go](/raft/rafttest/interaction_env_handler_process_ready.go) | Go | 73 | 0 | 10 | 83 |
| [raft/rafttest/interaction\_env\_handler\_propose.go](/raft/rafttest/interaction_env_handler_propose.go) | Go | 29 | 0 | 6 | 35 |
| [raft/rafttest/interaction\_env\_handler\_propose\_conf\_change.go](/raft/rafttest/interaction_env_handler_propose_conf_change.go) | Go | 75 | 0 | 9 | 84 |
| [raft/rafttest/interaction\_env\_handler\_raft\_log.go](/raft/rafttest/interaction_env_handler_raft_log.go) | Go | 49 | 0 | 7 | 56 |
| [raft/rafttest/interaction\_env\_handler\_raftstate.go](/raft/rafttest/interaction_env_handler_raftstate.go) | Go | 44 | 0 | 6 | 50 |
| [raft/rafttest/interaction\_env\_handler\_report\_unreachable.go](/raft/rafttest/interaction_env_handler_report_unreachable.go) | Go | 27 | 0 | 4 | 31 |
| [raft/rafttest/interaction\_env\_handler\_send\_snapshot.go](/raft/rafttest/interaction_env_handler_send_snapshot.go) | Go | 44 | 0 | 7 | 51 |
| [raft/rafttest/interaction\_env\_handler\_set\_randomized\_election\_timeout.go](/raft/rafttest/interaction_env_handler_set_randomized_election_timeout.go) | Go | 29 | 0 | 6 | 35 |
| [raft/rafttest/interaction\_env\_handler\_stabilize.go](/raft/rafttest/interaction_env_handler_stabilize.go) | Go | 123 | 0 | 10 | 133 |
| [raft/rafttest/interaction\_env\_handler\_status.go](/raft/rafttest/interaction_env_handler_status.go) | Go | 37 | 0 | 7 | 44 |
| [raft/rafttest/interaction\_env\_handler\_tick.go](/raft/rafttest/interaction_env_handler_tick.go) | Go | 33 | 0 | 7 | 40 |
| [raft/rafttest/interaction\_env\_handler\_transfer\_leadership.go](/raft/rafttest/interaction_env_handler_transfer_leadership.go) | Go | 36 | 0 | 6 | 42 |
| [raft/rafttest/interaction\_env\_logger.go](/raft/rafttest/interaction_env_logger.go) | Go | 112 | 0 | 27 | 139 |
| [raft/rafttest/network.go](/raft/rafttest/network.go) | Go | 139 | 0 | 27 | 166 |
| [raft/rafttest/network\_test.go](/raft/rafttest/network_test.go) | Go | 60 | 0 | 12 | 72 |
| [raft/rafttest/node.go](/raft/rafttest/node.go) | Go | 144 | 0 | 15 | 159 |
| [raft/rafttest/node\_bench\_test.go](/raft/rafttest/node_bench_test.go) | Go | 43 | 0 | 10 | 53 |
| [raft/rafttest/node\_test.go](/raft/rafttest/node_test.go) | Go | 136 | 0 | 35 | 171 |
| [raft/rawnode.go](/raft/rawnode.go) | Go | 518 | 0 | 45 | 563 |
| [raft/rawnode\_test.go](/raft/rawnode_test.go) | Go | 959 | 0 | 118 | 1,077 |
| [raft/read\_only.go](/raft/read_only.go) | Go | 106 | 0 | 16 | 122 |
| [raft/state\_trace.go](/raft/state_trace.go) | Go | 294 | 0 | 46 | 340 |
| [raft/state\_trace\_nop.go](/raft/state_trace_nop.go) | Go | 35 | 0 | 18 | 53 |
| [raft/status.go](/raft/status.go) | Go | 89 | 0 | 17 | 106 |
| [raft/storage.go](/raft/storage.go) | Go | 271 | 0 | 40 | 311 |
| [raft/storage\_test.go](/raft/storage_test.go) | Go | 215 | 0 | 33 | 248 |
| [raft/testdata/async\_storage\_writes.txt](/raft/testdata/async_storage_writes.txt) | Plain Text | 825 | 0 | 45 | 870 |
| [raft/testdata/async\_storage\_writes\_append\_aba\_race.txt](/raft/testdata/async_storage_writes_append_aba_race.txt) | Plain Text | 461 | 0 | 57 | 518 |
| [raft/testdata/campaign.txt](/raft/testdata/campaign.txt) | Plain Text | 115 | 0 | 4 | 119 |
| [raft/testdata/campaign\_learner\_must\_vote.txt](/raft/testdata/campaign_learner_must_vote.txt) | Plain Text | 146 | 0 | 14 | 160 |
| [raft/testdata/checkquorum.txt](/raft/testdata/checkquorum.txt) | Plain Text | 221 | 0 | 16 | 237 |
| [raft/testdata/confchange\_disable\_validation.txt](/raft/testdata/confchange_disable_validation.txt) | Plain Text | 68 | 0 | 9 | 77 |
| [raft/testdata/confchange\_v1\_add\_single.txt](/raft/testdata/confchange_v1_add_single.txt) | Plain Text | 90 | 0 | 7 | 97 |
| [raft/testdata/confchange\_v1\_remove\_leader.txt](/raft/testdata/confchange_v1_remove_leader.txt) | Plain Text | 230 | 0 | 21 | 251 |
| [raft/testdata/confchange\_v1\_remove\_leader\_stepdown.txt](/raft/testdata/confchange_v1_remove_leader_stepdown.txt) | Plain Text | 172 | 0 | 19 | 191 |
| [raft/testdata/confchange\_v2\_add\_double\_auto.txt](/raft/testdata/confchange_v2_add_double_auto.txt) | Plain Text | 384 | 0 | 21 | 405 |
| [raft/testdata/confchange\_v2\_add\_double\_implicit.txt](/raft/testdata/confchange_v2_add_double_implicit.txt) | Plain Text | 129 | 0 | 8 | 137 |
| [raft/testdata/confchange\_v2\_add\_single\_auto.txt](/raft/testdata/confchange_v2_add_single_auto.txt) | Plain Text | 91 | 0 | 7 | 98 |
| [raft/testdata/confchange\_v2\_add\_single\_explicit.txt](/raft/testdata/confchange_v2_add_single_explicit.txt) | Plain Text | 194 | 0 | 12 | 206 |
| [raft/testdata/confchange\_v2\_replace\_leader.txt](/raft/testdata/confchange_v2_replace_leader.txt) | Plain Text | 401 | 0 | 19 | 420 |
| [raft/testdata/confchange\_v2\_replace\_leader\_stepdown.txt](/raft/testdata/confchange_v2_replace_leader_stepdown.txt) | Plain Text | 175 | 0 | 18 | 193 |
| [raft/testdata/forget\_leader.txt](/raft/testdata/forget_leader.txt) | Plain Text | 164 | 0 | 29 | 193 |
| [raft/testdata/forget\_leader\_prevote\_checkquorum.txt](/raft/testdata/forget_leader_prevote_checkquorum.txt) | Plain Text | 207 | 0 | 29 | 236 |
| [raft/testdata/forget\_leader\_read\_only\_lease\_based.txt](/raft/testdata/forget_leader_read_only_lease_based.txt) | Plain Text | 24 | 0 | 7 | 31 |
| [raft/testdata/heartbeat\_resp\_recovers\_from\_probing.txt](/raft/testdata/heartbeat_resp_recovers_from_probing.txt) | Plain Text | 79 | 0 | 12 | 91 |
| [raft/testdata/lagging\_commit.txt](/raft/testdata/lagging_commit.txt) | Plain Text | 156 | 0 | 19 | 175 |
| [raft/testdata/prevote.txt](/raft/testdata/prevote.txt) | Plain Text | 249 | 0 | 17 | 266 |
| [raft/testdata/prevote\_checkquorum.txt](/raft/testdata/prevote_checkquorum.txt) | Plain Text | 327 | 0 | 19 | 346 |
| [raft/testdata/probe\_and\_replicate.txt](/raft/testdata/probe_and_replicate.txt) | Plain Text | 693 | 0 | 78 | 771 |
| [raft/testdata/replicate\_pause.txt](/raft/testdata/replicate_pause.txt) | Plain Text | 157 | 0 | 34 | 191 |
| [raft/testdata/single\_node.txt](/raft/testdata/single_node.txt) | Plain Text | 31 | 0 | 4 | 35 |
| [raft/testdata/slow\_follower\_after\_compaction.txt](/raft/testdata/slow_follower_after_compaction.txt) | Plain Text | 96 | 0 | 26 | 122 |
| [raft/testdata/snapshot\_succeed\_via\_app\_resp.txt](/raft/testdata/snapshot_succeed_via_app_resp.txt) | Plain Text | 129 | 0 | 19 | 148 |
| [raft/testdata/snapshot\_succeed\_via\_app\_resp\_behind.txt](/raft/testdata/snapshot_succeed_via_app_resp_behind.txt) | Plain Text | 141 | 0 | 27 | 168 |
| [raft/tla/MCetcdraft.cfg](/raft/tla/MCetcdraft.cfg) | tlaplus_cfg | 44 | 14 | 11 | 69 |
| [raft/tla/MCetcdraft.tla](/raft/tla/MCetcdraft.tla) | TLA+ | 56 | 47 | 17 | 120 |
| [raft/tla/Traceetcdraft.cfg](/raft/tla/Traceetcdraft.cfg) | tlaplus_cfg | 35 | 29 | 11 | 75 |
| [raft/tla/Traceetcdraft.tla](/raft/tla/Traceetcdraft.tla) | TLA+ | 349 | 53 | 77 | 479 |
| [raft/tla/etcdraft.cfg](/raft/tla/etcdraft.cfg) | tlaplus_cfg | 29 | 15 | 10 | 54 |
| [raft/tla/etcdraft.tla](/raft/tla/etcdraft.tla) | TLA+ | 547 | 264 | 116 | 927 |
| [raft/tla/example.ndjson](/raft/tla/example.ndjson) | tlaplus_ndjson | 4,888 | 0 | 1 | 4,889 |
| [raft/tools/mod/go.mod](/raft/tools/mod/go.mod) | Go Module File | 82 | 0 | 5 | 87 |
| [raft/tools/mod/go.sum](/raft/tools/mod/go.sum) | Go Checksum File | 342 | 0 | 1 | 343 |
| [raft/tools/mod/libs.go](/raft/tools/mod/libs.go) | Go | 22 | 0 | 5 | 27 |
| [raft/tools/mod/tools.go](/raft/tools/mod/tools.go) | Go | 37 | 0 | 6 | 43 |
| [raft/tracker/inflights.go](/raft/tracker/inflights.go) | Go | 127 | 0 | 17 | 144 |
| [raft/tracker/inflights\_test.go](/raft/tracker/inflights_test.go) | Go | 225 | 0 | 32 | 257 |
| [raft/tracker/progress.go](/raft/tracker/progress.go) | Go | 289 | 0 | 26 | 315 |
| [raft/tracker/progress\_test.go](/raft/tracker/progress_test.go) | Go | 197 | 0 | 15 | 212 |
| [raft/tracker/state.go](/raft/tracker/state.go) | Go | 37 | 0 | 6 | 43 |
| [raft/tracker/tracker.go](/raft/tracker/tracker.go) | Go | 256 | 0 | 26 | 282 |
| [raft/types.go](/raft/types.go) | Go | 97 | 0 | 10 | 107 |
| [raft/types\_test.go](/raft/types_test.go) | Go | 86 | 0 | 9 | 95 |
| [raft/util.go](/raft/util.go) | Go | 293 | 0 | 33 | 326 |
| [raft/util\_test.go](/raft/util_test.go) | Go | 139 | 0 | 13 | 152 |

[Summary](results.md) / Details / [Diff Summary](diff.md) / [Diff Details](diff-details.md)