"use client";

import Image from "next/image";
import { useRef, useState } from "react";
import { getUploadURL, updateProduct } from "@/lib/api";

interface Props {
  productId: string;
  currentImageUrl?: string;
  onUploadComplete: (imageUrl: string) => void;
}

type UploadState = "idle" | "uploading" | "saving" | "done" | "error";

export default function ImageUploader({ productId, currentImageUrl, onUploadComplete }: Props) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [state, setState] = useState<UploadState>("idle");
  const [progress, setProgress] = useState(0);
  const [errorMsg, setErrorMsg] = useState("");
  const [previewUrl, setPreviewUrl] = useState(currentImageUrl);

  async function handleFile(file: File) {
    if (!file.type.startsWith("image/")) {
      setErrorMsg("Please select a JPEG or PNG image.");
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setErrorMsg("Image must be under 5MB.");
      return;
    }

    const contentType = file.type === "image/png" ? "image/png" : "image/jpeg";
    setErrorMsg("");
    setState("uploading");
    setProgress(0);

    try {
      // Step 1: Get pre-signed URL from backend
      const { upload_url, image_url } = await getUploadURL(productId, contentType);

      // Step 2: PUT file directly to S3 (never touches backend)
      const xhr = new XMLHttpRequest();
      await new Promise<void>((resolve, reject) => {
        xhr.upload.addEventListener("progress", (e) => {
          if (e.lengthComputable) {
            setProgress(Math.round((e.loaded / e.total) * 100));
          }
        });
        xhr.addEventListener("load", () => {
          if (xhr.status >= 200 && xhr.status < 300) {
            resolve();
          } else {
            reject(new Error(`S3 upload failed: ${xhr.status}`));
          }
        });
        xhr.addEventListener("error", () => reject(new Error("Upload failed")));
        xhr.open("PUT", upload_url);
        xhr.setRequestHeader("Content-Type", contentType);
        xhr.send(file);
      });

      // Step 3: Save the CloudFront image URL to the product record
      setState("saving");
      await updateProduct(productId, { image_url });

      setPreviewUrl(image_url);
      setState("done");
      onUploadComplete(image_url);
    } catch (err: unknown) {
      setState("error");
      setErrorMsg(err instanceof Error ? err.message : "Upload failed. Please try again.");
    }
  }

  function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (file) handleFile(file);
  }

  function handleDrop(e: React.DragEvent) {
    e.preventDefault();
    const file = e.dataTransfer.files[0];
    if (file) handleFile(file);
  }

  const busy = state === "uploading" || state === "saving";

  return (
    <div className="space-y-3">
      <div
        onDrop={handleDrop}
        onDragOver={(e) => e.preventDefault()}
        className={`relative border-2 border-dashed rounded-xl overflow-hidden cursor-pointer transition-colors
          ${busy ? "border-espresso-300 bg-espresso-50" : "border-espresso-200 hover:border-espresso-400 bg-white"}`}
        onClick={() => !busy && inputRef.current?.click()}
        style={{ minHeight: "160px" }}
      >
        {previewUrl ? (
          <div className="relative h-40 w-full">
            <Image
              src={previewUrl}
              alt="Product image"
              fill
              className="object-contain p-2"
              sizes="400px"
            />
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center py-10 text-espresso-400">
            <svg className="w-8 h-8 mb-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
            <p className="text-sm">Click or drag to upload</p>
            <p className="text-xs mt-1">JPEG or PNG, max 5MB</p>
          </div>
        )}

        {busy && (
          <div className="absolute inset-0 bg-white/80 flex flex-col items-center justify-center">
            <div className="w-48 bg-espresso-100 rounded-full h-2 overflow-hidden">
              <div
                className="bg-espresso-600 h-2 transition-all duration-200"
                style={{ width: `${state === "saving" ? 100 : progress}%` }}
              />
            </div>
            <p className="text-sm text-espresso-600 mt-2">
              {state === "saving" ? "Saving…" : `Uploading ${progress}%`}
            </p>
          </div>
        )}
      </div>

      {state === "done" && (
        <p className="text-sm text-green-600">Image uploaded successfully.</p>
      )}
      {errorMsg && (
        <p className="text-sm text-red-600">{errorMsg}</p>
      )}

      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png"
        className="hidden"
        onChange={handleChange}
      />

      {(previewUrl || state === "done") && !busy && (
        <button
          type="button"
          onClick={() => !busy && inputRef.current?.click()}
          className="text-sm text-espresso-500 hover:text-espresso-800 underline transition-colors"
        >
          Replace image
        </button>
      )}
    </div>
  );
}
