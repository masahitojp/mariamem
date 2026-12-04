# Keep the default InnoDB buffer pool at 16 MiB

**Status: 16 MiB retained; an 8 MiB default for everyone was not adopted.**
The maintainer closed [#88](https://github.com/masahitojp/mariamem/issues/88)
as a completed comparison with a no-change decision, not an adoption.

The [fixed comparison](https://github.com/masahitojp/mariamem/issues/88#issuecomment-6742416905)
used a roughly 27.6 MiB table and the same binary at both settings (product
baseline `279fa530d03cab1bd025df91bf5130bbf845a721`, measurement source
`9a8944545ef11a43ebd09cc70e5171413874b711`, Go 1.27.3 on macOS arm64).
At 8 MiB, retained RSS fell by about 8 MiB per held child and typical Fork was
shorter. But the full scan and the Fork–scan–update–Close sequence were slower
in all five pairs. The trade-off does not justify changing the default for
workloads with different working sets. Keep the [original measurements](https://github.com/masahitojp/mariamem/blob/697f0019b8f1d60a12f74ecf447a66b375229198/benchmarks/issue88largecurrent/results/README.md)
under their original conditions; retained RSS was not peak RSS.

Revisit the default only with a like-for-like comparison across small and
large working sets that considers memory, SQL and the complete test lifecycle.
Choosing a pool size per workload is a separate proposal ([#144](https://github.com/masahitojp/mariamem/issues/144)),
and the adopted [allocation alignment fix](buffer-pool-alignment.md) does not
change capacity. Neither is ruled out by the no-change decision.
