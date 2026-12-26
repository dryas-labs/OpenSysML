# DRYAS engine changes

**English** | [简体中文](CHANGES.zh-Hans.md)

This integration branch starts from [Open-MBEE v0.14.1](https://github.com/Open-MBEE/OpenSysML/releases/tag/v0.14.1)
and ports selected changes from [DRYAS e06589ee2](https://github.com/dryas-labs/OpenSysML/commit/e06589ee2a4eaf1f7409960523a3d31d7c86ccef).
It does not change the engine installed by Systrace.

| Area | Behaviour |
| --- | --- |
| Native queries | The three experimental stdio queries preserve their request and response envelopes. Ambiguous inherited-member identities are rejected. |
| Completion | Ordinary completion offers visible imports, aliases and short names. It suppresses suggestions in comments. Clients can resolve documentation on demand. |
| Outline | Document symbols show the declaration kind, reference modifier and written types, including multiple and conjugated types. |
| Type checking | After a name failure, explicit typing and independent scalar errors remain visible. Structural feature bindings wait for complete name resolution. Mutual specialization retains feature types, and cross features preserve implicit part typing. |
| Upstream behaviour | Keep upstream import precedence, metaclass distinguishability, cycle warnings, implicit part typing and owned-documentation lookup. |

See [upstream decisions](UPSTREAM.md) and [build and regression instructions](docs/project/dryas-maintenance.md).
