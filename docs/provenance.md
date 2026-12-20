# Source provenance

The initial decisions are preserved from the two J0 issue records on 20 December 2026.

| Document | Adopted source |
|---|---|
| [ADR 0001](adr/0001-composition.md) | [Framework #2](https://github.com/kitsunium/framework/issues/2#issuecomment-7877019984) |
| [Qualification](qualification.md) | [Framework #3](https://github.com/kitsunium/framework/issues/3#issuecomment-7880868669) |

The migration starts at [SDK 1238291](https://github.com/kitsunium/sdk/tree/12382916293b103da4751c8dd2f24e1276f8c65b).
The [integrated reference](https://github.com/kitsunium/sdk/tree/6d9e3ec42d673cd12b31be813502042f5ed48700/docs/migration)
pins the inventory, test vectors and costs. Its [MIT notice](https://github.com/kitsunium/sdk/blob/6d9e3ec42d673cd12b31be813502042f5ed48700/LICENSE)
is retained in [LICENSE](../LICENSE). No SDK implementation moved in J0.

For each transfer record the originating revision, package or model, destination,
license notices, changes to public behavior and test evidence here or in a linked
decision. Preserve third-party attribution separately. Regenerate derived sources
from their recorded inputs. Never copy a private SDK dependency into a provider.
