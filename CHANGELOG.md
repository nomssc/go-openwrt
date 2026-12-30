## [v0.3.0] - 2026-12-30

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Activities/Sparkles.png" alt="Sparkles" width="25"/> Added

- `ErrUtilityNotInstalled` in `uci`, `initd`, and `rpc` for missing utilities; `rpc` detects it both locally and over SSH.
- Child processes are now terminated as a process group when the context is cancelled, and SSH sessions wait for their cleanup.

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25"/> Changed

- Reworked error sentinels and messages: `ErrArgumentsMalformed`, `ErrMemoryRanDry`, `ErrPermissionsMissed`, `ErrContentsDamaged`, `ErrPathNotFound`, and `ErrUtilityNotInstalled`.
- Unhandled errors from `rpc`, `uci`, and `initd` are no longer wrapped in repeated module prefixes; classified errors keep their original cause via `%w`.
