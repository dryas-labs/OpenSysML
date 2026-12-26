# Upstream contributions

**English** | [简体中文](UPSTREAM.zh-Hans.md)

[PR #981](https://github.com/Open-MBEE/OpenSysML/pull/981) closed without merging.
This branch uses the upstream implementation of [hidden imports](https://github.com/Open-MBEE/OpenSysML/pull/1062)
and [metaclass distinguishability](https://github.com/Open-MBEE/OpenSysML/pull/2853).
Two imported part definitions named C hide each other. A part definition and an
attribute definition named C are distinguishable under this rule.

The engine also retains upstream [implicit part typing](https://github.com/Open-MBEE/OpenSysML/pull/1484),
[cycle warnings](https://github.com/Open-MBEE/OpenSysML/pull/2865) and
[owned documentation](https://github.com/Open-MBEE/OpenSysML/pull/2128).
The remaining [downstream changes](CHANGES.md) are maintained independently.
Upstream acceptance and release timing are decided by Open-MBEE maintainers.

## Fork CI

The DRYAS Engine CI workflow checks pushes and pull requests targeting the integration
branch or main, and supports manual runs. It compiles and checks the engine on Ubuntu
and Windows. See [local checks](docs/project/dryas-maintenance.md). This workflow does
not publish a release.

## License and attribution maintenance

Preserve LICENSE, applicable copyright and attribution notices, and applicable
upstream NOTICE content. Modified upstream files must carry prominent modification
notices. A Git commit or SPDX identifier alone is not a replacement. Keep a short
file-level description and maintain user-facing changes separately. Preserve all
original notices when adding DRYAS attribution; do not claim unchanged upstream code.

For formats without comments, choose a format-supported notice mechanism and
verify consumers still work. Preserve exact comparisons when regenerating fixtures.

Keep new maintenance documentation in English and Simplified Chinese (zh-Hans).
Legal texts retain their original wording. Upstream legacy documents are not
implicitly claimed to have a complete translation.

## Distribution checklist

- Include LICENSE and applicable NOTICE files in source and binary distributions.
- Record the exact source revision, downstream changes and supported build identifier.
- Inventory shipped components and dependencies; preserve their separate licenses.
- The OMG-derived bundled library is EPL-2.0; OpenSysML library extensions are
  Apache-2.0. Preserve the library NOTICE and license and satisfy applicable source
  availability requirements when distributing it. Do not describe an engine bundle
  as entirely Apache-2.0 without reviewing its contents.
- Check the actual release archive, installer or VSIX; repository files alone do
  not prove that notices reached recipients. Contributing a PR does not replace
  redistribution obligations.
- Do not imply upstream endorsement or treat the license as a general trademark grant.

This records maintenance requirements; it is not a claim that every existing
packaging target has completed a release license inventory.
