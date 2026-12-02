import { describe, expect, it } from "vitest";
import {
  createMultipartFormData,
  isMultipartResource,
} from "./multipartFormData";

describe("lounge JSON mutations", () => {
  it("does not accept uploads for lounge items", () => {
    expect(isMultipartResource("lounge-items")).toBe(false);
    expect(() => createMultipartFormData("lounge-items", {})).toThrow(
      "does not use multipart",
    );
  });
});

describe("recruitment page content", () => {
  it("serializes the editorial content and maps both images to named parts", () => {
    const content = {
      intro: { en: "**English**", sv: "**Svenska**" },
      faq: [{ id: "host", answer: { en: "Fair ({{fairDates}})" } }],
    };
    const pmImage = new File(["pm"], "pm.png", { type: "image/png" });
    const quoteImage = new File(["quote"], "quote.jpg", { type: "image/jpeg" });
    const form = createMultipartFormData("recruitment-page-contents", {
      content,
      pmProfileId: 108,
      pmImageUrl: { rawFile: pmImage },
      testimonialImageUrl: { rawFile: quoteImage },
    });
    expect(form.get("content")).toBe(JSON.stringify(content));
    expect(form.get("pmProfileId")).toBe("108");
    expect(form.get("pmImageUrl")).toEqual(pmImage);
    expect(form.get("testimonialImageUrl")).toEqual(quoteImage);
    expect(form.has("file")).toBe(false);
  });

  it("can clear an override without replacing the other fields", () => {
    const form = createMultipartFormData("recruitment-page-contents", {
      pmImageUrl: null,
    });
    expect(Array.from(form.entries())).toEqual([["pmImageUrl", ""]]);
  });
});
