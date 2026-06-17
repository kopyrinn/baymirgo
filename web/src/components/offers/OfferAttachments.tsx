'use client';

import React from 'react';
import { DirectFileViewer } from '@/components/ui';

interface OfferAttachmentsProps {
  attachmentPaths: string[];
  className?: string;
}

const OfferAttachments: React.FC<OfferAttachmentsProps> = ({
  attachmentPaths,
  className
}) => {
  if (!attachmentPaths || attachmentPaths.length === 0) {
    return (
      <div className="text-sm text-gray-500 dark:text-gray-400 py-2">
        No attachments found
      </div>
    );
  }

  return (
    <div className={className}>
      <DirectFileViewer
        storagePaths={attachmentPaths}
        showPreview={true}
        maxPreviewSize={10}
      />
    </div>
  );
};

export default OfferAttachments;
