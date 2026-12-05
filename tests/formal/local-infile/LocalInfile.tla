---------------------------- MODULE LocalInfile ----------------------------
EXTENDS TLC

CONSTANT Variant

\* One LOCAL statement, with an independent peer connection. Permission is
\* a client-side choice; the server knows only the guest-wide switch and
\* the client's negotiated capability. The setting is sampled at admission.
VARIABLES phase, enabled, capable, allowed, onAtAdmission, fileRequested,
          sentBytes, pending, rows, outcome, peerUsable

vars == <<phase, enabled, capable, allowed, onAtAdmission, fileRequested,
          sentBytes, pending, rows, outcome, peerUsable>>

Init == /\ phase = "ready"
        /\ enabled = FALSE
        /\ capable \in BOOLEAN
        /\ allowed \in BOOLEAN
        /\ onAtAdmission = FALSE
        /\ fileRequested = FALSE
        /\ sentBytes = FALSE
        /\ pending = FALSE
        /\ rows = 0
        /\ outcome = "none"
        /\ peerUsable = TRUE

Toggle == /\ enabled' = ~enabled
          /\ UNCHANGED <<phase, capable, allowed, onAtAdmission, fileRequested,
                         sentBytes, pending, rows, outcome, peerUsable>>

Begin == /\ phase = "ready"
         /\ onAtAdmission' = enabled
         /\ pending' = TRUE
         /\ IF (enabled \/ Variant = "ignore-off") /\ (capable \/ Variant = "ignore-capability")
               THEN /\ phase' = "requested"
                    /\ fileRequested' = TRUE
                    /\ outcome' = "none"
                    /\ UNCHANGED rows
               ELSE /\ phase' = "await-final"
                    /\ fileRequested' = FALSE
                    /\ IF ~enabled /\ Variant = "fallback"
                          THEN /\ outcome' = "fallback"
                               /\ rows' = 2
                          ELSE /\ outcome' = IF ~enabled THEN "disabled" ELSE "no-capability"
                               /\ UNCHANGED rows
         /\ UNCHANGED <<enabled, capable, allowed, sentBytes, peerUsable>>

SendFirstData == /\ phase = "requested"
                 /\ (allowed \/ Variant = "ignore-file-permission")
                 /\ phase' = "uploading"
                 /\ sentBytes' = TRUE
                 /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                                pending, rows, outcome, peerUsable>>

\* The selected driver refuses the file, sends no data, and consumes the
\* exchange's final response. This is distinct from an abrupt socket close.
RefuseFile == /\ phase = "requested"
              /\ ~allowed
              /\ phase' = "await-final"
              /\ outcome' = "client-denied"
              /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                             sentBytes, pending, rows, peerUsable>>

FinishUpload == /\ phase = "uploading"
                /\ phase' = "await-final"
                /\ outcome' = "loaded"
                /\ rows' = 2
                /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                               sentBytes, pending, peerUsable>>

\* Scope is the tested InnoDB fixture, cut after the first data write and
\* before the client sends EOF. Other failures/commit boundaries are omitted.
CutAfterFirstData == /\ phase = "uploading"
                     /\ phase' = "retiring"
                     /\ outcome' = "cut"
                     /\ rows' = IF Variant = "partial-commit" THEN 1 ELSE 0
                     /\ peerUsable' = (Variant # "poison-peer")
                     /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                                    sentBytes, pending>>

Retire == /\ phase = "retiring"
          /\ Variant # "no-retire"
          /\ phase' = "retired"
          /\ pending' = FALSE
          /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                         sentBytes, rows, outcome, peerUsable>>

ConsumeFinal == /\ phase = "await-final"
                /\ phase' = "idle-after"
                /\ pending' = FALSE
                /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                               sentBytes, rows, outcome, peerUsable>>

Followup == /\ (phase = "idle-after" \/ (Variant = "reuse-early" /\ phase = "await-final"))
            /\ phase' = "reused"
            /\ UNCHANGED <<enabled, capable, allowed, onAtAdmission, fileRequested,
                           sentBytes, pending, rows, outcome, peerUsable>>

Next == Toggle \/ Begin \/ SendFirstData \/ RefuseFile \/ FinishUpload \/
        CutAfterFirstData \/ Retire \/ ConsumeFinal \/ Followup

Spec == Init /\ [][Next]_vars /\ WF_vars(Retire)

TypeOK == /\ phase \in {"ready", "requested", "uploading", "await-final",
                         "retiring", "retired", "idle-after", "reused"}
          /\ {enabled, capable, allowed, onAtAdmission, fileRequested,
               sentBytes, pending, peerUsable} \subseteq BOOLEAN
          /\ rows \in {0, 1, 2}
          /\ outcome \in {"none", "loaded", "disabled", "no-capability", "client-denied", "cut", "fallback"}

RequestRequiresServerOptIn == fileRequested => onAtAdmission
RequestRequiresCapability == fileRequested => capable
OnlyAllowedFileSendsBytes == sentBytes => (fileRequested /\ allowed)
NoLocalFallback == outcome # "fallback"
ReuseOnlyAfterFinal == phase = "reused" => ~pending
ObservedCutLeavesNoRows == outcome = "cut" => rows = 0
ObservedCutIsLocal == outcome = "cut" => peerUsable
RetirementProgress == (phase = "retiring") ~> (phase = "retired")

\* Check reachability by asking TLC to refute these in the reference model.
NotLoaded == outcome # "loaded"
NotServerDisabled == outcome # "disabled"
NotCapabilityDenied == outcome # "no-capability"
NotClientDenied == outcome # "client-denied"
NotRetiredAfterUpload == phase # "retired"
NotReusedAfterClientRefusal == ~(phase = "reused" /\ outcome = "client-denied")
=============================================================================
