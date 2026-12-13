import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import type { FileRecord } from '@/lib/api/types';

import { client } from '@/lib/api/client';
import { components } from '@/types/api-generated';
import { computeSHA256 } from '@/utils/hash';

export interface UseFileUploadOptions {
  category: string;
  onError?: (error: Error) => void;
  onSuccess?: (file: FileRecord) => void;
  ownerId: string;
  ownerType: string;
}

type PresignedResponse = {
  file?: FileRecord | null;
  upload_url?: string | null;
} | null | undefined;

function putPresignedFile({ file, uploadUrl, setProgress, t }: {
  file: File;
  uploadUrl: string;
  setProgress: (progress: number) => void;
  t: (key: string) => string;
}) {
  return new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open('PUT', uploadUrl, true);
    xhr.setRequestHeader('Content-Type', file.type || 'application/octet-stream');
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) setProgress(Math.round((event.loaded / event.total) * 100));
    };
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve();
      else reject(new Error(t('errors.s3_upload_failed')));
    };
    xhr.onerror = () => { reject(new Error(t('errors.network_error'))); };
    xhr.send(file);
  });
}

async function requestPresignedUpload({ file, category, ownerId, ownerType, t }: {
  file: File;
  category: string;
  ownerId: string;
  ownerType: string;
  t: (key: string) => string;
}) {
  try {
    const { data } = await client.POST<PresignedResponse>("/api/v1/files/presigned", {
      body: {
        category,
        file_name: file.name,
        file_size: file.size,
        mime_type: file.type || "application/octet-stream",
        owner_id: ownerId,
        owner_type: ownerType,
      } satisfies components["schemas"]["CreateUploadUrlRequest"],
    });
    if (!data?.file || !data.upload_url) throw new Error(t("errors.presigned_url_failed"));
    return { file: data.file, upload_url: data.upload_url };
  } catch (err) {
    const uploadErr = err as { message?: string } | null | undefined;
    throw new Error(uploadErr?.message ?? t("errors.presigned_url_failed"));
  }
}

export function useFileUpload({
  category,
  ownerType,
  ownerId,
  onSuccess,
  onError,
}: UseFileUploadOptions) {
  const { t } = useTranslation();
  const [progress, setProgress] = useState(0);

  const uploadMutation = useMutation({
    mutationFn: async (file: File) => {
      setProgress(0);
      const isLargeFile = file.size > 5 * 1024 * 1024; // 5MB threshold
      const contentHash = await computeSHA256(file);

      if (!isLargeFile) {
        // Direct buffer upload
        const formData = new FormData();
        formData.append('file', file);
        formData.append('category', category);
        formData.append('owner_type', ownerType);
        formData.append('owner_id', ownerId);
        formData.append('content_hash', contentHash); // Ready for backend support

        // FormData upload: the generated schema body type is incompatible with
        // FormData at runtime, so we bridge the body with `never` (output
        // position). openapi-fetch's defaultBodySerializer handles FormData
        // natively, so no custom serializer is needed. See coding-standard §10.1.
        try {
          const { data } = await client.POST<FileRecord>('/api/v1/files/upload', {
            body: formData,
          });
          setProgress(100);
          return data;
        } catch (error) {
          const message = error instanceof Error && error.message ? error.message : t("errors.upload_failed");
          throw new Error(message);
        }
      } else {
        const { file: dbFile, upload_url } = await requestPresignedUpload({
          file, category, ownerId, ownerType, t,
        });

        await putPresignedFile({ file, uploadUrl: upload_url, setProgress, t });

        return dbFile;
      }
    },
    onSuccess: (data) => {
      onSuccess?.(data);
    },
    onError: (err) => {
      onError?.(err);
    }
  });

  return {
    upload: uploadMutation.mutate,
    uploadAsync: uploadMutation.mutateAsync,
    isUploading: uploadMutation.isPending,
    progress,
    error: uploadMutation.error,
  };
}
