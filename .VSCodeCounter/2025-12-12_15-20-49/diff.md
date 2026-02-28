# Diff Summary

Date : 2025-12-12 15:20:49

Directory /mnt/d/OpenProjects/etcd-3.6.6/server

Total : 546 files,  46048 codes, -493 comments, 7069 blanks, all 52624 lines

[Summary](results.md) / [Details](details.md) / Diff Summary / [Diff Details](diff-details.md)

## Languages
| language | files | code | comment | blank | total |
| :--- | ---: | ---: | ---: | ---: | ---: |
| Go | 478 | 59,560 | 0 | 8,133 | 67,693 |
| Protocol Buffers | 6 | 53 | -33 | 27 | 47 |
| Go Module File | 3 | -14 | 2 | -1 | -13 |
| tlaplus_cfg | 3 | -108 | -58 | -32 | -198 |
| Go Checksum File | 3 | -148 | 0 | -1 | -149 |
| YAML | 8 | -237 | -40 | -24 | -301 |
| TLA+ | 3 | -952 | -364 | -210 | -1,526 |
| tlaplus_ndjson | 1 | -4,888 | 0 | -1 | -4,889 |
| Plain Text | 41 | -7,218 | 0 | -822 | -8,040 |

## Directories
| path | files | code | comment | blank | total |
| :--- | ---: | ---: | ---: | ---: | ---: |
| . | 546 | 46,048 | -493 | 7,069 | 52,624 |
| . (Files) | 3 | 355 | 2 | 15 | 372 |
| .. | 147 | -36,332 | -549 | -3,824 | -40,705 |
| ../raft | 147 | -36,332 | -549 | -3,824 | -40,705 |
| ../raft (Files) | 34 | -14,177 | -9 | -1,930 | -16,116 |
| ../raft/.github | 7 | -187 | -31 | -23 | -241 |
| ../raft/.github (Files) | 1 | -10 | 0 | -2 | -12 |
| ../raft/.github/workflows | 6 | -177 | -31 | -21 | -229 |
| ../raft/confchange | 14 | -1,234 | 0 | -158 | -1,392 |
| ../raft/confchange (Files) | 5 | -908 | 0 | -96 | -1,004 |
| ../raft/confchange/testdata | 9 | -326 | 0 | -62 | -388 |
| ../raft/quorum | 12 | -1,480 | 0 | -258 | -1,738 |
| ../raft/quorum (Files) | 8 | -743 | 0 | -95 | -838 |
| ../raft/quorum/testdata | 4 | -737 | 0 | -163 | -900 |
| ../raft/raftpb | 6 | -3,407 | -87 | -173 | -3,667 |
| ../raft/rafttest | 29 | -2,130 | 0 | -303 | -2,433 |
| ../raft/testdata | 28 | -6,155 | 0 | -597 | -6,752 |
| ../raft/tla | 7 | -5,948 | -422 | -243 | -6,613 |
| ../raft/tools | 4 | -483 | 0 | -17 | -500 |
| ../raft/tools/mod | 4 | -483 | 0 | -17 | -500 |
| ../raft/tracker | 6 | -1,131 | 0 | -122 | -1,253 |
| auth | 14 | 3,476 | 0 | 633 | 4,109 |
| config | 4 | 599 | 0 | 105 | 704 |
| embed | 14 | 4,606 | 0 | 513 | 5,119 |
| etcdmain | 9 | 3,341 | 0 | 395 | 3,736 |
| etcdserver | 181 | 38,956 | 52 | 4,730 | 43,738 |
| etcdserver (Files) | 23 | 9,072 | 0 | 1,097 | 10,169 |
| etcdserver/api | 132 | 24,755 | 52 | 3,079 | 27,886 |
| etcdserver/api (Files) | 3 | 131 | 0 | 22 | 153 |
| etcdserver/api/etcdhttp | 12 | 1,645 | 0 | 173 | 1,818 |
| etcdserver/api/etcdhttp (Files) | 10 | 1,558 | 0 | 158 | 1,716 |
| etcdserver/api/etcdhttp/types | 2 | 87 | 0 | 15 | 102 |
| etcdserver/api/membership | 12 | 2,885 | 0 | 307 | 3,192 |
| etcdserver/api/rafthttp | 29 | 5,350 | 0 | 656 | 6,006 |
| etcdserver/api/snap | 8 | 1,101 | 0 | 122 | 1,223 |
| etcdserver/api/snap (Files) | 6 | 760 | 0 | 98 | 858 |
| etcdserver/api/snap/snappb | 2 | 341 | 0 | 24 | 365 |
| etcdserver/api/v2discovery | 2 | 906 | 0 | 85 | 991 |
| etcdserver/api/v2error | 2 | 184 | 0 | 28 | 212 |
| etcdserver/api/v2stats | 3 | 324 | 0 | 65 | 389 |
| etcdserver/api/v2store | 21 | 3,081 | 0 | 626 | 3,707 |
| etcdserver/api/v3alarm | 1 | 109 | 0 | 20 | 129 |
| etcdserver/api/v3client | 2 | 95 | 0 | 18 | 113 |
| etcdserver/api/v3compactor | 7 | 709 | 0 | 127 | 836 |
| etcdserver/api/v3discovery | 2 | 1,140 | 0 | 151 | 1,291 |
| etcdserver/api/v3election | 5 | 3,002 | 31 | 180 | 3,213 |
| etcdserver/api/v3election (Files) | 2 | 137 | 0 | 15 | 152 |
| etcdserver/api/v3election/v3electionpb | 3 | 2,865 | 31 | 165 | 3,061 |
| etcdserver/api/v3election/v3electionpb (Files) | 2 | 2,493 | 31 | 141 | 2,665 |
| etcdserver/api/v3election/v3electionpb/gw | 1 | 372 | 0 | 24 | 396 |
| etcdserver/api/v3lock | 5 | 1,384 | 21 | 102 | 1,507 |
| etcdserver/api/v3lock (Files) | 2 | 64 | 0 | 10 | 74 |
| etcdserver/api/v3lock/v3lockpb | 3 | 1,320 | 21 | 92 | 1,433 |
| etcdserver/api/v3lock/v3lockpb (Files) | 2 | 1,117 | 21 | 74 | 1,212 |
| etcdserver/api/v3lock/v3lockpb/gw | 1 | 203 | 0 | 18 | 221 |
| etcdserver/api/v3rpc | 18 | 2,709 | 0 | 397 | 3,106 |
| etcdserver/apply | 7 | 1,917 | 0 | 204 | 2,121 |
| etcdserver/cindex | 3 | 293 | 0 | 51 | 344 |
| etcdserver/errors | 1 | 49 | 0 | 6 | 55 |
| etcdserver/txn | 7 | 1,686 | 0 | 156 | 1,842 |
| etcdserver/version | 8 | 1,184 | 0 | 137 | 1,321 |
| features | 1 | 100 | 0 | 9 | 109 |
| internal | 17 | 4,999 | 0 | 766 | 5,765 |
| internal/clientv2 | 17 | 4,999 | 0 | 766 | 5,765 |
| lease | 13 | 2,959 | 0 | 446 | 3,405 |
| lease (Files) | 8 | 1,876 | 0 | 351 | 2,227 |
| lease/leasehttp | 3 | 361 | 0 | 53 | 414 |
| lease/leasepb | 2 | 722 | 0 | 42 | 764 |
| mock | 6 | 282 | 0 | 55 | 337 |
| mock/mockstorage | 2 | 67 | 0 | 14 | 81 |
| mock/mockstore | 2 | 160 | 0 | 30 | 190 |
| mock/mockwait | 2 | 55 | 0 | 11 | 66 |
| proxy | 32 | 3,203 | 0 | 545 | 3,748 |
| proxy/grpcproxy | 29 | 2,870 | 0 | 499 | 3,369 |
| proxy/grpcproxy (Files) | 18 | 2,123 | 0 | 318 | 2,441 |
| proxy/grpcproxy/adapter | 10 | 602 | 0 | 152 | 754 |
| proxy/grpcproxy/cache | 1 | 145 | 0 | 29 | 174 |
| proxy/tcpproxy | 3 | 333 | 0 | 46 | 379 |
| storage | 103 | 19,361 | 2 | 2,654 | 22,017 |
| storage (Files) | 6 | 603 | 0 | 81 | 684 |
| storage/backend | 19 | 2,793 | 0 | 472 | 3,265 |
| storage/backend (Files) | 18 | 2,748 | 0 | 463 | 3,211 |
| storage/backend/testing | 1 | 45 | 0 | 9 | 54 |
| storage/datadir | 3 | 95 | 0 | 22 | 117 |
| storage/mvcc | 31 | 8,642 | 0 | 1,190 | 9,832 |
| storage/mvcc (Files) | 30 | 8,508 | 0 | 1,174 | 9,682 |
| storage/mvcc/testutil | 1 | 134 | 0 | 16 | 150 |
| storage/schema | 24 | 2,841 | 0 | 367 | 3,208 |
| storage/wal | 20 | 4,387 | 2 | 522 | 4,911 |
| storage/wal (Files) | 15 | 3,618 | 0 | 467 | 4,085 |
| storage/wal/testing | 1 | 84 | 0 | 9 | 93 |
| storage/wal/walpb | 4 | 685 | 2 | 46 | 733 |
| verify | 2 | 143 | 0 | 27 | 170 |

[Summary](results.md) / [Details](details.md) / Diff Summary / [Diff Details](diff-details.md)