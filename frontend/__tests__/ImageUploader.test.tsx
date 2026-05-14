/**
 * @jest-environment jsdom
 */

import React from "react";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import "@testing-library/jest-dom";
import ImageUploader from "@/components/ImageUploader";

// Mock the api module
jest.mock("@/lib/api", () => ({
  getUploadURL: jest.fn(),
  updateProduct: jest.fn(),
}));

import { getUploadURL, updateProduct } from "@/lib/api";

const mockGetUploadURL = getUploadURL as jest.MockedFunction<typeof getUploadURL>;
const mockUpdateProduct = updateProduct as jest.MockedFunction<typeof updateProduct>;

// Minimal XMLHttpRequest mock
class MockXHR {
  upload = { addEventListener: jest.fn() };
  status = 200;
  open = jest.fn();
  setRequestHeader = jest.fn();
  send = jest.fn(function (this: MockXHR) {
    // Simulate successful upload
    const loadEvent = new Event("load");
    this.dispatchEvent(loadEvent);
  });
  addEventListener = jest.fn((event: string, handler: () => void) => {
    if (event === "load") {
      // Store for manual trigger
      (this as any)._loadHandler = handler;
    }
  });
  dispatchEvent = jest.fn(function (this: MockXHR, event: Event) {
    if (event.type === "load" && (this as any)._loadHandler) {
      (this as any)._loadHandler();
    }
  });
}

describe("ImageUploader", () => {
  beforeEach(() => {
    jest.clearAllMocks();
    (global as any).XMLHttpRequest = MockXHR;
  });

  it("renders upload area with instructions", () => {
    render(
      <ImageUploader
        productId="test-id"
        onUploadComplete={jest.fn()}
      />,
    );
    expect(screen.getByText(/click or drag to upload/i)).toBeInTheDocument();
    expect(screen.getByText(/jpeg or png, max 5mb/i)).toBeInTheDocument();
  });

  it("shows error for unsupported file type", async () => {
    render(
      <ImageUploader
        productId="test-id"
        onUploadComplete={jest.fn()}
      />,
    );

    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(["gif content"], "image.gif", { type: "image/gif" });

    fireEvent.change(input, { target: { files: [file] } });

    await waitFor(() => {
      expect(screen.getByText(/jpeg or png/i)).toBeInTheDocument();
    });

    expect(mockGetUploadURL).not.toHaveBeenCalled();
  });

  it("shows error for file over 5MB", async () => {
    render(
      <ImageUploader
        productId="test-id"
        onUploadComplete={jest.fn()}
      />,
    );

    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    const bigContent = new Uint8Array(6 * 1024 * 1024);
    const file = new File([bigContent], "big.jpg", { type: "image/jpeg" });

    fireEvent.change(input, { target: { files: [file] } });

    await waitFor(() => {
      expect(screen.getByText(/under 5mb/i)).toBeInTheDocument();
    });
  });

  it("calls onUploadComplete with image URL after successful upload", async () => {
    const onUploadComplete = jest.fn();
    const imageUrl = "https://cdn.example.com/products/test-id/abc.jpg";

    mockGetUploadURL.mockResolvedValue({
      upload_url: "https://s3.example.com/presigned",
      image_url: imageUrl,
    });
    mockUpdateProduct.mockResolvedValue({} as any);

    render(
      <ImageUploader
        productId="test-id"
        onUploadComplete={onUploadComplete}
      />,
    );

    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    const file = new File(["jpeg content"], "photo.jpg", { type: "image/jpeg" });

    fireEvent.change(input, { target: { files: [file] } });

    await waitFor(() => {
      expect(onUploadComplete).toHaveBeenCalledWith(imageUrl);
    });

    expect(mockGetUploadURL).toHaveBeenCalledWith("test-id", "image/jpeg");
    expect(mockUpdateProduct).toHaveBeenCalledWith("test-id", { image_url: imageUrl });
  });
});
