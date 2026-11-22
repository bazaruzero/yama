# Time range picker retrospective

The operator approved working range selection on November 22 and requested one-minute and five-minute presets. Both scopes now offer those presets. Request-bound tests cover each new global preset and a one-minute panel override; template tests check their presence in both controls.

The initial controls shipped before their change handler was complete. Real browser checks now exercise immediate changes alongside inherited and overridden panels, sharing, navigation and polling. Rendering tests cover dense daily data and preserve full-data extrema. The URL remains the source of viewer state and no dependencies were added.
