import React from "react";
import {createRoot} from "react-dom/client";
window.React = React;
const root = createRoot(document.querySelector("#root"));
const resourceFixture = new URLSearchParams(location.search).has("resource-fixture");
window.extensionsAPI = {
  registerResourceExtension(Component) {
    if (resourceFixture) {
      window.renderResourceFixture = application => root.render(
        <Component
          application={application}
          resource={{kind: "Application", metadata: application.metadata}}
          tree={{nodes: []}}
        />
      );
    }
  },
  registerSystemLevelExtension(Component) {
    if (!resourceFixture) root.render(<Component />);
  }
};
