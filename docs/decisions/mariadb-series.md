# Let users choose the default or a fixed MariaDB LTS series

The root Go module and the default `mariamem` Python package follow the latest
**supported** MariaDB LTS. A fixed series lets an application stay on its
engine and receive fixes when the default advances. Aim to offer roughly the
two most recent LTS series and maintain each offered series for its upstream
LTS maintenance period. Two is not a hard cap during overlapping maintenance.
This is not a promise to backfill older releases, ship previews, or load two
engine series in one process.

- **Go:** keep the root import stable; its versioned guest dependency supplies
  only the selected engine. The fixed 12 import is
  `github.com/masahitojp/mariamem/mariadb12` ([decision #276](https://github.com/masahitojp/mariamem/issues/276)).
  For the initial split, publish the guest-free root first and verify its ZIP
  at the public Go proxy's `@latest` before publishing the fixed-series tag.
  Otherwise discovery can fetch the old guest-bearing root. [#290](https://github.com/masahitojp/mariamem/issues/290)
  owns candidate selection and publication progress.
- **Python:** the selected fixed-12 distribution name is `mariamem-mariadb12`
  and its import name is `mariamem_mariadb12`. Each wheel must carry the host
  for its own series. These names are a design decision, not an installation
  announcement; see [#289](https://github.com/masahitojp/mariamem/issues/289).
- **Default-series changes:** provide the fixed 12 paths and announce migration
  before moving the defaults to 13. Use a minor version change while on 0.x.
  Series share a version scheme, but series-specific fixes may ship separately.
  [#291](https://github.com/masahitojp/mariamem/issues/291) owns that transition;
  the policy alone does not approve it.

Use [published releases](https://github.com/masahitojp/mariamem/releases) for
availability, not module paths or package names found on `main`.
