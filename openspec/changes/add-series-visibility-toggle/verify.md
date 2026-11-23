# Series visibility verification

The baseline ignored a filtered URL and fetched all series. Server tests now verify visible-only requests, invalid selection fallback, color identity and selected summary. Renderer tests cover Hidden propagation, selected scaling, semantic controls and empty-series legends.

Chrome verified actual plain, Ctrl and Cmd clicks, All and sole-visible restoration, sharing, Back/Forward, punctuation in names, and repeated invalid names. Mock logs confirmed only visible metrics were fetched during zoom, manual refresh while Off, and five-second polling. Moscow time labels remained correct. Empty/error selection recovered through hidden chips. A 390-pixel viewport wrapped chips without overflow. With delayed responses, rapid modifier clicks used the current URL selection and keyboard focus survived replacement.

Repository lint, tests, OpenSpec validation and standalone build passed. The local dashboard serves the updated binary. Operator approval and archive remain pending before final series delivery.
