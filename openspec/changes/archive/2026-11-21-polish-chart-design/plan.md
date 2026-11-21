## Implementation plan
1. In internal/web/chart, assert the new markup on dense, sparse, and multi-series inputs. Run the package tests red, implement the renderer, then run them green. Expose server-prepared targets for pointer inspection.
2. In internal/web/server, assert embedded assets and fragment behavior. Implement delegated pointer inspection, refresh restoration, responsive typography and semantic chips. Verify panel errors recover.
3. Update dashboard documentation. Run make lint, make test and OpenSpec validation. Record evidence and manual review steps before the next feature.
