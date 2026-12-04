# P1 fixture wire baseline (pre-native wire)

`acceptance.json` pins this fixture's inspected source to
`c4354afa5c912201995e4fcf2429e314f95c8338`. The command, capability and file
hash assertions are in that contract. The inspected greeting advertised
`CLIENT_FOUND_ROWS` (bit 2); the [Go regression](https://github.com/masahitojp/mariamem/issues/231)
checks default and opt-in affected-row counts.

This is the fixture's inspected baseline, not an inventory or runtime PASS
for today's native-wire implementation. It is separate from the historical
wire-gap inventory and from the [earlier Issue94 baseline](../../../docs/reviews/issue94-wire-inventory.md).
The [original inspected inventory](https://github.com/masahitojp/mariamem/blob/dc737171231875bf70d24cd3e0461c0233b4b2a6/docs/prepared-output-wire-inventory.md)
records the additional prepared-output boundaries and source history.
