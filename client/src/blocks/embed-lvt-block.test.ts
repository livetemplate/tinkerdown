/**
 * Tests for EmbedLvtBlock: an embedded app does not own the docs page.
 */

import { LiveTemplateClient } from "@livetemplate/client";
import { EmbedLvtBlock } from "./embed-lvt-block";
import { PersistenceManager } from "../core/persistence-manager";

describe("EmbedLvtBlock", () => {
  beforeEach(() => {
    document.title = "Sync across tabs and users";
    document.body.innerHTML = `<div id="b" data-embed-server="http://app.test" data-embed-path="/pubsub"><div data-lvt-id-pending="lvt-app"><p>app</p></div></div>`;
    jest.spyOn(LiveTemplateClient.prototype, "connect").mockResolvedValue(undefined);
  });

  afterEach(() => jest.restoreAllMocks());

  it("keeps the page title when the embedded app sends one", () => {
    const block = new EmbedLvtBlock(
      { id: "lvt-0", element: document.getElementById("b")!, metadata: {} } as any,
      new PersistenceManager() as any
    );
    block.initialize();

    const client = (block as any).client;
    expect(client).toBeTruthy();
    client.setDocumentTitle("Pubsub — LiveTemplate UI Pattern Recipes");

    expect(document.title).toBe("Sync across tabs and users");
  });
});
