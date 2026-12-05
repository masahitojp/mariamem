# MySQL connection protocol limits

## Bounded input pipelining (since 0.6.2)

The local endpoint accepts commands sent before the previous response has been
received. Execution and responses remain serial on each physical connection;
this does not enable concurrent SQL execution. Multi-statement COM_QUERY is
a separate existing capability, selected by the client flag; pipelining does not
change its contract. Existing command, SQL, packet and capability limits still apply.

Pending raw input is limited to **1,048,581 bytes per physical connection**:
the size of one maximum accepted command frame (1MiB SQL budget plus command
byte and four-byte frame header). This is a cumulative byte limit and can hold
several small commands. It is not a command-count limit or an overall RSS limit.
The limit is fixed; there is no new SDK setting.

If additional input exceeds that limit on a connection, **only that offending
connection is terminated** (its active query is killed and any uncommitted
transaction is rolled back during session cleanup); other physical connections
and the database instance itself continue operating normally. Only if the
offending worker cannot be terminated within the session deadline does the
instance fall back to fatal termination ([decision](decisions/abandoned-response-retirement.md)). Reduce outstanding requests or disable
the driver's pipelining for large bursts.

## Abandoned responses retire one session

A client can disappear after the server has started writing a response, or after
the server requested a `LOAD DATA LOCAL INFILE` file and before the client answers.
The server then cannot deliver that exchange, and the client cannot be relied on
to release it. **Only that physical connection is retired**: its worker is killed,
its uncommitted transaction is rolled back during cleanup, and other connections
and new connections keep working. As with input overflow, the instance falls back
to fatal termination only if the worker cannot finish retiring within the session
deadline. Retiring the session asserts nothing about how much of the abandoned
response the client received, and nothing about the guest's engine state beyond
what session rollback and cleanup provide. A client-side `LOCAL` refusal that
then closes is this case: the refused file is never read and no row is inserted.

Disconnect monitoring continues after future input arrives, including when the
buffer is full. Query deadlines and owner shutdown retain their existing abort
behavior. Ordinary SQL errors still return their SQL error and permit subsequent
commands. Each new command is checked against stopping/quiescence admission,
including commands already buffered in memory.

These are endpoint semantics, not a declaration of support for every driver,
ORM, version or arbitrary pipeline depth. The bounded Prisma comparison uses
Node 24.22.1, Prisma/client/official MariaDB adapter 7.10.1 and mariadb 3.5.4.
The zero-parameter prepared and last-statement-alias fixes are included in
0.6.2. There is no Node SDK addition.

See [current wire compatibility](compatibility.md#wire-scope) for the
native-wire profile and its evidence limits. The
[original pipelining decision](decisions/issue94-bounded-pipeline.md) and
[scope of the retired Go wire handler](decisions/legacy-go-wire-scope.md) describe earlier
implementations, not the native-wire capability list.
