# LOCAL INFILE state models

These bounded TLA+ models clarify the MariaDB 12.3.4 native-wire contract for
[#308](https://github.com/masahitojp/mariamem/issues/308). They use the local
candidate at `1c9f70ce67454623f9ab6f003033a57ce658299d` as the reference, not the
legacy embedded fallback. Run with Java 11 or later and the TLC asset from
[Development checks](../../../.github/workflows/check.yml):

```sh
sh tests/formal/local-infile/check.sh /absolute/path/to/tla2tools.jar
```

The runner checks the expected TLC result for each case. Two reference models
must pass; eight reachability probes must exhibit the named state, and eleven
mutants must violate the named property. These are local model checks, not
currently run by PR CI. The existing Go real-guest smoke remains separate.

## One direct TCP transfer (`LocalInfile.tla`)

| State / event | Allowed transition and observable result |
| --- | --- |
| Ready; server OFF, or server ON but client lacks `CLIENT_LOCAL_FILES` | Server rejects `LOCAL` before a file request; zero rows. No fallback to a guest file. Consume the final error, then reuse the connection. |
| Ready; server ON and client advertises the capability | Server requests the file. This does not authorize the client to send it. |
| Requested; client does not allow the file | No file data. The selected driver refuses and consumes the final response; the synchronized connection can serve another statement. |
| Requested; client permits the file | Send file data. Completing the upload yields two fixture rows and a final response; socket reuse follows receipt of that response, not just file EOF. |
| First upload write, then abrupt socket close | In the selected InnoDB test, the interrupted session retires, zero rows remain and the peer stays usable. The interrupted socket is not reused. |

The server setting is sampled at admission; disabling new requests is not a
claim that MariaDB revokes a transfer in progress. Client capability and file
permission vary independently, so the two rejection mechanisms are not
conflated. `pending` represents the unsynchronized exchange and distinguishes
finishing or refusing a file from consuming the final response. The model does
not require the client and server to report the same result for a local client
refusal. It checks the selected retirement path under weak fairness for enabled
retirement; it does not prove elapsed time or progress when cleanup stalls.

Mutants demonstrate the model detects missing server or client gates, a guest
file fallback from `LOCAL`, early reuse, a partial commit or peer failure on the
selected cutoff, and a stuck retirement. They are not claims that the candidate
exhibits those defects.

## Instance defaults (`LocalInfileScope.tla`)

`setting[d]` is the DB's runtime-wide switch, distinct from file permission in
any client. `lastSet[d]` is a model oracle for the explicit `SET GLOBAL` in that
instance. Two independent DBs start OFF. Keep preserves the source's setting;
Forks start OFF even if the source is ON, and enabling a Fork does not enable
its sibling. The two models do not combine simultaneous upload and capture;
existing [Snapshot models](../snapshot/README.md) cover the ownership boundary.

The reference state space includes Keep with an enabled source followed by an
OFF Fork, and a Fork that opts in while its sibling stays OFF. The model detects
cross-instance writes, resetting the source on Keep, and inheriting enablement
in a Fork. It does not model arbitrary SQL persistence or restoration.

## What the result does and does not establish

- The real-guest boundary is [`tests/gointegration/local_infile_test.go`](../../gointegration/local_infile_test.go): run `go test -tags=integration -p 1 -count=1 -run '^TestLoadDataLocal' ./tests/gointegration` on a built candidate. Go and the fixed `mysqlclient` direct TCP trial are separate evidence from model checking.
- The models deliberately omit wire bytes, backpressure, packet/CSV sizes,
  compression, general disconnect/cancel timing, native allocator code and
  routing. A model PASS is not driver coverage, a universal rollback or
  isolation guarantee, or evidence of implementation refinement.
- Product status at the model baseline: common native-wire candidate locally
  tested; actual application routing unknown and routing unchanged. Exact
  source/linked guest attribution and the independent canonical builds remain
  open. This model neither satisfies those checks nor authorizes merge or release.
