import { bindAttachment } from '@/api/project/attachment';

/**
 * 业务单保存成功后，将表单内已上传附件挂接到合同/支付/审计。
 */
export async function bindAttachmentAfterSave({ projectId, filePath, contractId, paymentId, auditId }) {
  if (!projectId || !filePath) {
    return;
  }
  if (!contractId && !paymentId && !auditId) {
    return;
  }
  await bindAttachment({
    projectId,
    filePath,
    contractId: contractId || 0,
    paymentId: paymentId || 0,
    auditId: auditId || 0,
  });
}

/**
 * 批量绑定多个附件路径到业务记录。
 */
export async function bindAttachmentsAfterSave({ projectId, filePaths, contractId, paymentId, auditId }) {
  for (const filePath of filePaths || []) {
    await bindAttachmentAfterSave({ projectId, filePath, contractId, paymentId, auditId });
  }
}
