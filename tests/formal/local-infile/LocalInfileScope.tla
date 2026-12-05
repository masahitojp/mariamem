------------------------- MODULE LocalInfileScope --------------------------
EXTENDS TLC

CONSTANT Variant

Source == "source"
Other == "other"
Children == {"fork-a", "fork-b"}
Databases == {Source, Other} \cup Children

\* Two independently started DBs, one Keep on Source, up to two Forks.
\* lastSet is a specification oracle: only an explicit SET for d can change
\* its expected runtime setting. Capturing files is not copying a process.
VARIABLES running, setting, lastSet, captured

vars == <<running, setting, lastSet, captured>>

Init == /\ running = {Source, Other}
        /\ setting = [d \in Databases |-> FALSE]
        /\ lastSet = [d \in Databases |-> FALSE]
        /\ captured = FALSE

SetGlobal(d, value) == /\ d \in running
                       /\ IF Variant = "shared-switch"
                             THEN setting' = [x \in Databases |-> IF x \in running THEN value ELSE setting[x]]
                             ELSE setting' = [setting EXCEPT ![d] = value]
                       /\ lastSet' = [lastSet EXCEPT ![d] = value]
                       /\ UNCHANGED <<running, captured>>

Keep == /\ ~captured
        /\ captured' = TRUE
        /\ setting' = IF Variant = "reset-on-keep" THEN [setting EXCEPT ![Source] = FALSE] ELSE setting
        /\ UNCHANGED <<running, lastSet>>

Fork(d) == /\ captured
           /\ d \notin running
           /\ running' = running \cup {d}
           /\ setting' = [setting EXCEPT ![d] = IF Variant = "inherit-switch" THEN setting[Source] ELSE FALSE]
           /\ UNCHANGED <<lastSet, captured>>

Next == \/ \E d \in Databases, value \in BOOLEAN : SetGlobal(d, value)
        \/ Keep
        \/ \E d \in Children : Fork(d)

Spec == Init /\ [][Next]_vars

TypeOK == /\ running \subseteq Databases
          /\ {Source, Other} \subseteq running
          /\ setting \in [Databases -> BOOLEAN]
          /\ lastSet \in [Databases -> BOOLEAN]
          /\ captured \in BOOLEAN

LocalToInstance == \A d \in running : setting[d] = lastSet[d]

\* Exercise both the fresh OFF fork and its ability to opt in separately,
\* with an enabled source and a sibling that remains OFF.
NotForkOffWhileSourceOn == ~(captured /\ setting[Source] /\
                            \E d \in (running \cap Children) : ~setting[d])
NotIndependentForkEnable == ~(running = Databases /\ setting[Source] /\ ~setting[Other] /\
                             setting["fork-a"] /\ ~setting["fork-b"])
=============================================================================
