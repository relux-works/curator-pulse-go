# Curator Pulse — Specification Snapshot (`.spec/`)

> Generated directly from published Axiloom `knowledge` nodes (`accepted`, `superseded`, `deprecated`, `retired`). Do not hand-edit; refresh via `axiloom spec sync --commit`.

- **Project:** `Curator Pulse` (`proj_xd5glidyhdre7dpgbkmv47uoum`)
- **Board Sequence (`board_seq`):** `549`
- **Published Nodes:** `27` (`49` epistemic edges)
- **Artifacts:** [SPEC-COMPILED.md](./SPEC-COMPILED.md) · [spec-graph.json](./spec-graph.json) · `./specs/<KEY>.md`

## Table of Contents & Status

| Key | Type | State | Support | Rev | Title |
|---|---|---|---|---|---|
| [AXIOM-001](./specs/AXIOM-001.md) | `axiom` | `accepted` | `supported` | r4 (`rev_tm44lnkqc2fc6y5kztgje6tvvm`) | AXIOM-001: Curator Pulse — Desired Facts, Stable Seats & Explicit Authority Boundaries |
| [SPEC-002](./specs/SPEC-002.md) | `spec` | `accepted` | `supported` | r7 (`rev_u4q6kqzepk5ev6bzamfhphmgp4`) | SPEC-002: Product Cards, Stable Seats & Preservation Architecture |
| [SPEC-003](./specs/SPEC-003.md) | `spec` | `accepted` | `supported` | r6 (`rev_spnonctbw2mhhhscclequgblni`) | SPEC-003: Product-Card v3.1 Source Reader & Explicit Compatibility |
| [SPEC-004](./specs/SPEC-004.md) | `spec` | `accepted` | `supported` | r6 (`rev_cnmk3vzk5lwadba5btuquznxiu`) | SPEC-004: Closed product-card/v4 Format & Admission Premises |
| [SPEC-005](./specs/SPEC-005.md) | `spec` | `accepted` | `supported` | r6 (`rev_jyyhl2hrljfh2rjspglaw3r6ma`) | SPEC-005: Read-Only Card Validator, Rooted Layout & Deterministic Diagnostics |
| [SPEC-006](./specs/SPEC-006.md) | `spec` | `accepted` | `supported` | r6 (`rev_scehmpfnuy2hkkqmjxb7bvdbx4`) | SPEC-006: Explicit v3-to-v4 Conversion & Atomic Destination Publication |
| [SPEC-007](./specs/SPEC-007.md) | `spec` | `accepted` | `supported` | r6 (`rev_todmyb34zynv7osr4hnpn44dtq`) | SPEC-007: Read-Only Pilot Change Checker & Exact Byte-for-Byte Rollback Verification |
| [SPEC-008](./specs/SPEC-008.md) | `spec` | `accepted` | `supported` | r6 (`rev_fmtvhwxqhmhgez4rfsbhbepcq4`) | SPEC-008: Explicit Local Unsigned Self Query & Trusted Input Custody |
| [SPEC-009](./specs/SPEC-009.md) | `spec` | `accepted` | `supported` | r6 (`rev_3dhrg5cahyiyigtx43kwdqszp4`) | SPEC-009: Legacy Declared Self Environment & Launch-Coordinate Boundary |
| [SPEC-010](./specs/SPEC-010.md) | `spec` | `accepted` | `supported` | r6 (`rev_pfkwkjuqzqfqvtdhal4i54x3ru`) | SPEC-010: Company Inventory (company-card/v1) & Explicit Pinned-Source Discovery |
| [SPEC-011](./specs/SPEC-011.md) | `spec` | `accepted` | `supported` | r6 (`rev_k6nmf337zjmiqcqqqvpzjzoywm`) | SPEC-011: Caller-Relative One-Card Hierarchy (pulse-view/v3) & External-Parent Boundaries |
| [SPEC-012](./specs/SPEC-012.md) | `spec` | `accepted` | `supported` | r6 (`rev_t7bwdrdhtrws7c2wegrqmz4uti`) | SPEC-012: Optional Paired Room Metadata & Declaration Preservation |
| [SPEC-013](./specs/SPEC-013.md) | `spec` | `accepted` | `supported` | r6 (`rev_oprsirxxkmsgiodfew56u7y7ue`) | SPEC-013: Declared Directed DM Descriptors & Exact Room Routes (pulse-view/v4) |
| [SPEC-014](./specs/SPEC-014.md) | `spec` | `accepted` | `supported` | r6 (`rev_kkstk7akb7qis44mqmpszy6csi`) | SPEC-014: Canonical Public-Key Descriptors & Key-Purpose Separation |
| [SPEC-015](./specs/SPEC-015.md) | `spec` | `accepted` | `supported` | r6 (`rev_qawwgef4bua775tf2cpgm2xxgi`) | SPEC-015: Product-Card v5 Human Membership & Declared Governance (pulse-view/v5) |
| [SPEC-016](./specs/SPEC-016.md) | `spec` | `accepted` | `supported` | r6 (`rev_4apqd5b3kkytk2cfbmsuvhaziu`) | SPEC-016: Product-Card v5 Self & Bounded Target Environment Projections (pulse-view/v6, v7) |
| [SPEC-017](./specs/SPEC-017.md) | `spec` | `accepted` | `supported` | r6 (`rev_5oafvcxb6tkpm4hxropke5kqdq`) | SPEC-017: Full DNS & Compact Messaging Naming Contract and Deferred Resolver |
| [SPEC-018](./specs/SPEC-018.md) | `spec` | `accepted` | `supported` | r6 (`rev_iijhjnkxb3gx7kmpwv4li42nvi`) | SPEC-018: Deferred Product Host, Public Identity-Key Registry & Cross-Operator Custody |
| [SPEC-019](./specs/SPEC-019.md) | `spec` | `accepted` | `supported` | r6 (`rev_dnabz6ygomhwndg6ps2ycicwry`) | SPEC-019: Historical Signed-Caller Successor & Protected Source/Visibility Contract |
| [SPEC-020](./specs/SPEC-020.md) | `spec` | `accepted` | `supported` | r6 (`rev_7kudzkrfadti25nro7pbrqtfom`) | SPEC-020: Deferred Messaging/Launcher Integration & Per-Member Migration Gates |
| [SPEC-021](./specs/SPEC-021.md) | `spec` | `accepted` | `supported` | r6 (`rev_udknox3ilkh76s3xq3xv6i2fve`) | SPEC-021: Skill Distribution, Reproducible Build Attribution & External Scratch Discipline |
| [REG-001](./specs/REG-001.md) | `registry` | `accepted` | `supported` | r6 (`rev_radszpcfaknqpn7crhw77vshfy`) | REG-001: Closed Rule Registry, Open Inputs & Implementation/Adoption Boundary Register |
| [CONF-001](./specs/CONF-001.md) | `conformance` | `accepted` | `supported` | r6 (`rev_vrna6cpkbiyymn6g2sr34v35py`) | CONF-001: V3/V4 Product-Card Conformance Corpus & Refusal Oracles |
| [CONF-002](./specs/CONF-002.md) | `conformance` | `accepted` | `supported` | r4 (`rev_rp34kchaomu46nkm2p5entajry`) | CONF-002: Conversion, Atomic Publication & Pilot Change-Check Conformance Suite |
| [CONF-003](./specs/CONF-003.md) | `conformance` | `accepted` | `supported` | r4 (`rev_vyfbxxvyvtiaequyyrsyibzvpa`) | CONF-003: Pulse Local Query, Environment, Discovery, Hierarchy & Routes Conformance Suite |
| [CONF-004](./specs/CONF-004.md) | `conformance` | `accepted` | `supported` | r4 (`rev_5yojqbmcsgsh36xhrkxqyrah2u`) | CONF-004: Product-Card v5 Public Keys, Governance & Bounded Environment Conformance Suite |
| [CONF-005](./specs/CONF-005.md) | `conformance` | `accepted` | `supported` | r4 (`rev_r6ndzztbidwnzshmty45ptkaui`) | CONF-005: Naming Vectors, Static Capability Admission & Build-Qualification Conformance Suite |
