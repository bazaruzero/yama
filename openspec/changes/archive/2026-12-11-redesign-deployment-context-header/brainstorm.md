# Deployment header discussion

The operator wants to see the port where Web UI is deployed and make the deployment header easier to scan. The identity that matters most when switching between dashboards or sharing a chart is the PostgreSQL database behind the readings.

The first mockup placed the three endpoints in one shallow strip. It saved vertical space and gave the endpoints equal emphasis. The second connected three illustrated nodes. It explained the deployment topology at a glance and used more vertical space. The operator chose the third mockup, which gives the PostgreSQL endpoint the larger area on the left and aligns the two service addresses on the right.

Show the Web UI process hostname and the bound TCP port. For a deployment where an HTTPS proxy accepts connections on `443` and forwards to `yama-web` on `8081`, the header shows `web-01:8081`. Keep the chosen layout compact in the dashboard and standalone chart. Stack the source above the service rows at phone width and let long addresses wrap in full.

The operator approved starting implementation directly on `main`. The Apply result is available for operator review before archival and the single final commit.
