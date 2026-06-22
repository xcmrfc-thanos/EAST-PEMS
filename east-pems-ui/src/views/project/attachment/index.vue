<template>
  <div class="project-page">
  <ProjectListLayout :query-model="queryForm" @search="handleQuery" @reset="handleReset">
    <template #query-first>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="projectId" label="所属项目">
          <a-select v-model="queryForm.projectId" placeholder="全部项目" allow-clear allow-search>
            <a-option v-for="item in projectOptions" :key="item.projectId" :value="item.projectId">
              {{ item.name }}（{{ item.code || item.projectId }}）
            </a-option>
          </a-select>
        </a-form-item>
      </a-col>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="contractId" label="关联合同">
          <a-select v-model="queryForm.contractId" placeholder="全部合同" allow-clear allow-search>
            <a-option v-for="item in contractOptions" :key="item.contractId" :value="item.contractId">
              {{ item.name }}（{{ item.code || item.contractId }}）
            </a-option>
          </a-select>
        </a-form-item>
      </a-col>
    </template>
    <template #query-more>
      <a-row :gutter="16" class="query-row-more">
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="paymentId" label="关联支付">
            <a-select v-model="queryForm.paymentId" placeholder="全部支付" allow-clear allow-search>
              <a-option v-for="item in paymentOptions" :key="item.paymentId" :value="item.paymentId">
                {{ paymentLabel(item) }}
              </a-option>
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="auditId" label="关联审计">
            <a-select v-model="queryForm.auditId" placeholder="全部审计" allow-clear allow-search>
              <a-option v-for="item in auditOptions" :key="item.auditId" :value="item.auditId">
                {{ auditLabel(item) }}
              </a-option>
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="category" label="资料分类">
            <a-select v-model="queryForm.category" placeholder="全部分类" allow-clear allow-search>
              <a-option v-for="item in categoryOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>
    </template>
    <template #toolbar>
      <a-space>
        <a-button type="primary" @click="handleAdd"><icon-plus /> 上传附件</a-button>
      </a-space>
    </template>

    <a-table
        :columns="columns"
        :data="tableData"
        :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: currentPage, pageSize: pager.pageSize }"
        row-key="attachmentId"
        @page-change="handlePageChange"
        @page-size-change="handlePageSizeChange"
      >
        <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
        <template #contractId="{ record }">{{ contractLabel(record.contractId) }}</template>
        <template #paymentId="{ record }">{{ paymentLabelById(record.paymentId) }}</template>
        <template #auditId="{ record }">{{ auditLabelById(record.auditId) }}</template>
        <template #category="{ record }">{{ categoryLabel(record.category) }}</template>
        <template #fileSize="{ record }">{{ formatFileSize(record.fileSize) }}</template>
        <template #createdAt="{ record }">{{ formatDate(record.createTime || record.createdAt) }}</template>
        <template #action="{ record }">
          <div class="action-group">
            <div class="action-item">
              <a-button class="action-button" type="text" size="small" @click="handleUpdate(record)"><icon-edit /> 修改</a-button>
            </div>
            <div class="action-item">
              <a-button class="action-button" type="text" size="small" @click="handlePreview(record)"><icon-eye /> 预览</a-button>
            </div>
            <div class="action-item">
              <a-button class="action-button" type="text" size="small" @click="handleDownload(record)"><icon-download /> 下载</a-button>
            </div>
            <div class="action-item">
              <a-popconfirm content="确认删除该附件吗？" @ok="handleDelete(record)">
                <a-button class="action-button" type="text" size="small" status="danger"><icon-delete /> 删除</a-button>
              </a-popconfirm>
            </div>
          </div>
        </template>
      </a-table>
  </ProjectListLayout>

    <a-modal
      v-model:visible="modalVisible"
      :title="modalForm.attachmentId ? '修改附件' : '上传附件'"
      :confirm-loading="isUploading"
      :on-before-ok="handleSubmit"
      unmount-on-close
      width="780px"
      @cancel="handleCancel"
    >
      <a-form ref="modalFormRef" :model="modalForm" :rules="rules" auto-label-width>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="projectId" label="所属项目">
              <a-select v-model="modalForm.projectId" placeholder="请选择项目" allow-clear allow-search @change="handleModalProjectChange">
                <a-option v-for="item in projectOptions" :key="item.projectId" :value="item.projectId">
                  {{ item.name }}（{{ item.code || item.projectId }}）
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="category" label="资料分类">
              <a-select v-model="modalForm.category" placeholder="请选择分类" allow-clear allow-search>
                <a-option v-for="item in categoryOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="contractId" label="关联合同">
              <a-select
                v-model="modalForm.contractId"
                placeholder="可选"
                allow-clear
                allow-search
                :disabled="!modalForm.projectId"
                @change="handleModalContractChange"
              >
                <a-option v-for="item in modalContractOptions" :key="item.contractId" :value="item.contractId">
                  {{ item.name }}（{{ item.code || item.contractId }}）
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="paymentId" label="关联支付">
              <a-select
                v-model="modalForm.paymentId"
                placeholder="可选"
                allow-clear
                allow-search
                :disabled="!modalForm.projectId"
              >
                <a-option v-for="item in modalPaymentOptions" :key="item.paymentId" :value="item.paymentId">
                  {{ paymentLabel(item) }}
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="auditId" label="关联审计">
              <a-select v-model="modalForm.auditId" placeholder="可选" allow-clear allow-search :disabled="!modalForm.projectId">
                <a-option v-for="item in modalAuditOptions" :key="item.auditId" :value="item.auditId">
                  {{ auditLabel(item) }}
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12"></a-col>
        </a-row>

        <a-form-item field="remark" label="备注">
          <a-textarea v-model="modalForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" placeholder="可选" />
        </a-form-item>

        <a-form-item field="file" :label="modalForm.attachmentId ? '替换文件' : '附件文件'">
          <div class="upload-field">
            <a-space>
              <a-button type="primary" @click="triggerFilePick"><icon-upload /> 选择文件</a-button>
              <span class="upload-file-name">{{ selectedFileName || '未选择文件' }}</span>
            </a-space>
            <input ref="fileInputRef" class="hidden-file-input" type="file" @change="handleFileChange" />
            <div class="upload-tip">
              {{ modalForm.attachmentId ? '不选择则保留当前文件，选择后将覆盖旧文件。' : '文件会自动保存到 data/files，超过 100MB 自动分片上传。' }}
            </div>
            <a-progress
              v-if="isUploading"
              :percent="toArcoProgressPercent(uploadPercent)"
              :status="uploadPercent >= 100 ? 'success' : 'normal'"
              size="small"
              style="width: 100%; margin-top: 8px"
            />
            <div v-if="isUploading && uploadStatusText" class="upload-status">{{ uploadStatusText }}</div>
          </div>
        </a-form-item>
      </a-form>
    </a-modal>

    <AttachmentPreviewModal ref="previewModalRef" />
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import ProjectListLayout from '@/components/ProjectListLayout.vue';
import AttachmentPreviewModal from '@/components/AttachmentPreviewModal.vue';
import { IconDelete, IconEdit, IconPlus, IconEye, IconUpload } from '@arco-design/web-vue/es/icon';
import { optionselect as getDictDataOptionselect } from '@/api/admin/sys-dict-data';
import { deleteAttachment, downloadAttachment, getAttachment, updateAttachment } from '@/api/project/attachment';
import { getContract, getContractByProject } from '@/api/project/contract';
import { getPayment } from '@/api/project/payment';
import { getAudit } from '@/api/project/audit';
import { getProject } from '@/api/project/project';
import {
  ATTACHMENT_CATEGORY_DICT_TYPE,
} from '@/constants/project';
import { getDictLabel, normalizeDictOptions } from '@/utils/dict';
import { formatUploadError, shouldUseChunkUpload, toArcoProgressPercent, uploadProjectAttachment } from '@/utils/chunk-upload';

const { proxy } = getCurrentInstance();
const route = useRoute();
const previewModalRef = ref(null);
const currentPage = ref(1);
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 10 });
const queryForm = reactive({ projectId: '', contractId: '', paymentId: '', auditId: '', category: '' });
const modalForm = reactive({
  attachmentId: 0,
  projectId: '',
  contractId: '',
  paymentId: '',
  auditId: '',
  category: '',
  remark: '',
});

const modalVisible = ref(false);
const fileInputRef = ref(null);
const selectedFile = ref(null);
const selectedFileName = ref('');
const isUploading = ref(false);
const uploadPercent = ref(0);
const uploadStatusText = ref('');

const projectOptions = ref([]);
const contractOptions = ref([]);
const paymentOptions = ref([]);
const auditOptions = ref([]);
const modalContractOptions = ref([]);
const modalPaymentOptions = ref([]);
const modalAuditOptions = ref([]);
const tableData = ref([]);

const categoryOptions = ref([]);

const columns = [
  { title: '附件ID', dataIndex: 'attachmentId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '关联支付', slotName: 'paymentId' },
  { title: '关联审计', slotName: 'auditId' },
  { title: '资料分类', slotName: 'category' },
  { title: '文件名', dataIndex: 'fileName' },
  { title: '文件大小', slotName: 'fileSize' },
  { title: '备注', dataIndex: 'remark' },
  { title: '上传时间', slotName: 'createdAt' },
  { title: '操作', slotName: 'action' },
];

const rules = {
  projectId: [{ required: true, message: '请选择所属项目' }],
  category: [{ required: true, message: '请选择资料分类' }],
};

const formatDate = (value) => (value ? String(value).replace('T', ' ').slice(0, 19) : '-');

const formatFileSize = (value) => {
  const size = Number(value || 0);
  if (!size) return '-';
  if (size < 1024) return `${size} B`;
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
  if (size < 1024 * 1024 * 1024) return `${(size / 1024 / 1024).toFixed(1)} MB`;
  return `${(size / 1024 / 1024 / 1024).toFixed(1)} GB`;
};

const queryValue = (value) => (Array.isArray(value) ? value[0] || '' : value || '');

const applyRouteQuery = () => {
  queryForm.projectId = queryValue(route.query.projectId);
  queryForm.contractId = queryValue(route.query.contractId);
  queryForm.paymentId = queryValue(route.query.paymentId);
  queryForm.auditId = queryValue(route.query.auditId);
  queryForm.category = queryValue(route.query.category);
  pager.pageIndex = 1;
  currentPage.value = 1;
};

const projectLabel = (projectId) => {
  const item = projectOptions.value.find((row) => row.projectId === projectId);
  return item ? `${item.name}（${item.code || item.projectId}）` : projectId || '-';
};

const contractLabel = (contractId) => {
  const item = contractOptions.value.find((row) => row.contractId === contractId);
  return item ? `${item.name}（${item.code || item.contractId}）` : contractId || '-';
};

const paymentLabel = (item) => {
  if (!item) return '-';
  const parts = [];
  if (item.batchNo) parts.push(item.batchNo);
  if (item.payDate) parts.push(item.payDate);
  if (item.amount !== undefined && item.amount !== null) parts.push(`¥${Number(item.amount || 0).toFixed(2)}`);
  return `${parts.join(' / ') || '支付记录'}（${item.batchNo || item.paymentId}）`;
};

const paymentLabelById = (paymentId) => {
  const item = paymentOptions.value.find((row) => row.paymentId === paymentId);
  return item ? paymentLabel(item) : paymentId || '-';
};

const auditLabel = (item) => {
  if (!item) return '-';
  const parts = [];
  if (item.batchNo) parts.push(item.batchNo);
  if (item.auditDate) parts.push(item.auditDate);
  if (item.auditAmount !== undefined && item.auditAmount !== null) parts.push(`¥${Number(item.auditAmount || 0).toFixed(2)}`);
  return `${parts.join(' / ') || '审计记录'}（${item.batchNo || item.auditId}）`;
};

const auditLabelById = (auditId) => {
  const item = auditOptions.value.find((row) => row.auditId === auditId);
  return item ? auditLabel(item) : auditId || '-';
};

const categoryLabel = (category) => getDictLabel(categoryOptions.value, category, category || '-');

const loadProjects = async () => {
  const res = await getProject({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    projectOptions.value = res.data.list || [];
  }
};

const loadCategoryOptions = async () => {
  const res = await getDictDataOptionselect({ dictType: ATTACHMENT_CATEGORY_DICT_TYPE });
  if (res.code === 200) {
    categoryOptions.value = normalizeDictOptions(res.data);
  }
};

const loadContracts = async () => {
  const res = await getContract({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    contractOptions.value = res.data.list || [];
  }
};

const loadPayments = async () => {
  const res = await getPayment({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    paymentOptions.value = res.data.list || [];
  }
};

const loadAudits = async () => {
  const res = await getAudit({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    auditOptions.value = res.data.list || [];
  }
};

const loadModalContracts = async (projectId) => {
  if (!projectId) {
    modalContractOptions.value = [];
    modalPaymentOptions.value = [];
    return;
  }
  const res = await getContractByProject(projectId);
  if (res.code === 200) {
    modalContractOptions.value = res.data || [];
  }
};

const loadModalPayments = async (projectId, contractId = '') => {
  if (!projectId) {
    modalPaymentOptions.value = [];
    return;
  }
  const params = {
    pageIndex: 1,
    pageSize: 9999,
    projectId,
  };
  if (contractId) {
    params.contractId = contractId;
  }
  const res = await getPayment(params);
  if (res.code === 200) {
    modalPaymentOptions.value = res.data.list || [];
  }
};

const loadModalAudits = async (projectId) => {
  if (!projectId) {
    modalAuditOptions.value = [];
    return;
  }
  const res = await getAudit({
    pageIndex: 1,
    pageSize: 9999,
    projectId,
  });
  if (res.code === 200) {
    modalAuditOptions.value = res.data.list || [];
  }
};

const loadTable = async () => {
  const res = await getAttachment({ ...pager, ...queryForm });
  if (res.code === 200) {
    tableData.value = res.data.list || [];
    pager.count = res.data.count || 0;
    pager.pageIndex = res.data.pageIndex || pager.pageIndex;
    pager.pageSize = res.data.pageSize || pager.pageSize;
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleQuery = async () => {
  pager.pageIndex = 1;
  currentPage.value = 1;
  await loadTable();
};

const handleReset = async () => {
  queryForm.projectId = '';
  queryForm.contractId = '';
  queryForm.paymentId = '';
  queryForm.auditId = '';
  queryForm.category = '';
  pager.pageIndex = 1;
  currentPage.value = 1;
  await loadTable();
};

const handlePageChange = async (page) => {
  pager.pageIndex = page;
  currentPage.value = page;
  await loadTable();
};

const handlePageSizeChange = async (pageSize) => {
  pager.pageSize = pageSize;
  pager.pageIndex = 1;
  currentPage.value = 1;
  await loadTable();
};

const resetModalForm = () => {
  Object.assign(modalForm, {
    attachmentId: 0,
    projectId: '',
    contractId: '',
    paymentId: '',
    auditId: '',
    category: '',
    remark: '',
  });
  selectedFile.value = null;
  selectedFileName.value = '';
  modalContractOptions.value = [];
  modalPaymentOptions.value = [];
  modalAuditOptions.value = [];
  if (fileInputRef.value) {
    fileInputRef.value.value = '';
  }
};

const handleAdd = () => {
  resetModalForm();
  modalVisible.value = true;
};

const handleModalProjectChange = async (projectId) => {
  modalForm.contractId = '';
  modalForm.paymentId = '';
  modalForm.auditId = '';
  await loadModalContracts(projectId);
  await loadModalPayments(projectId);
  await loadModalAudits(projectId);
};

const handleModalContractChange = async (contractId) => {
  await loadModalPayments(modalForm.projectId, contractId);
};

const triggerFilePick = () => {
  if (!modalForm.projectId) {
    proxy.$message.warning('请先选择所属项目');
    return;
  }
  if (!modalForm.category) {
    proxy.$message.warning('请先选择资料分类');
    return;
  }
  fileInputRef.value?.click();
};

const handleFileChange = (event) => {
  const file = event.target.files?.[0];
  selectedFile.value = file || null;
  if (file) {
    selectedFileName.value = file.name;
  } else if (!modalForm.attachmentId) {
    selectedFileName.value = '';
  }
};

const handlePreview = (record) => {
  previewModalRef.value?.open({
    attachmentId: record.attachmentId,
    fileName: record.fileName,
    filePath: record.filePath,
  });
};

const handleDownload = async (record) => {
  const blob = await downloadAttachment(record.attachmentId);
  downloadBlob(blob, record.fileName || `附件_${record.attachmentId}.pdf`);
};

const handleUpdate = async (record) => {
  modalVisible.value = true;
  selectedFile.value = null;
  selectedFileName.value = record.fileName || '';
  Object.assign(modalForm, {
    attachmentId: record.attachmentId,
    projectId: record.projectId,
    contractId: record.contractId || '',
    paymentId: record.paymentId || '',
    auditId: record.auditId || '',
    category: record.category || '',
    remark: record.remark || '',
  });
  await loadModalContracts(record.projectId);
  await loadModalPayments(record.projectId, record.contractId || '');
  await loadModalAudits(record.projectId);
};

const handleDelete = async (record) => {
  const res = await deleteAttachment({ id: record.attachmentId });
  if (res.code === 200) {
    proxy.$notification.success('删除成功');
    await loadTable();
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleSubmit = (done) => {
  proxy.$refs.modalFormRef.validate(async (errors) => {
    if (errors) {
      proxy.$message.error('表单校验失败');
      done(false);
      return;
    }
    if (!modalForm.attachmentId && !selectedFile.value) {
      proxy.$message.error('请选择上传文件');
      done(false);
      return;
    }

    try {
      isUploading.value = true;
      uploadPercent.value = 0;
      const meta = {
        projectId: modalForm.projectId,
        category: modalForm.category,
        contractId: modalForm.contractId || 0,
        paymentId: modalForm.paymentId || 0,
        auditId: modalForm.auditId || 0,
        remark: modalForm.remark || '',
        attachmentId: modalForm.attachmentId || 0,
      };

      let res;
      if (selectedFile.value && (shouldUseChunkUpload(selectedFile.value.size) || !modalForm.attachmentId)) {
        uploadStatusText.value = shouldUseChunkUpload(selectedFile.value.size) ? '分片上传中…' : '上传中…';
        res = await uploadProjectAttachment(selectedFile.value, meta, (pct) => {
          uploadPercent.value = pct;
        }, (text) => {
          uploadStatusText.value = text;
        });
      } else if (modalForm.attachmentId) {
        const formData = new FormData();
        formData.append('attachmentId', modalForm.attachmentId);
        formData.append('projectId', modalForm.projectId);
        formData.append('contractId', modalForm.contractId || '');
        formData.append('paymentId', modalForm.paymentId || '');
        formData.append('auditId', modalForm.auditId || '');
        formData.append('category', modalForm.category);
        formData.append('remark', modalForm.remark || '');
        if (selectedFile.value) {
          formData.append('file', selectedFile.value);
        }
        res = await updateAttachment(formData, {
          onUploadProgress: (event) => {
            if (event.total) {
              uploadPercent.value = Math.round((event.loaded / event.total) * 100);
            }
          },
        });
        if (res.code !== 200) {
          throw new Error(res.msg || '上传失败');
        }
      } else {
        proxy.$message.error('请选择上传文件');
        done(false);
        return;
      }

      if (res.code === 200) {
        proxy.$notification.success(modalForm.attachmentId ? '修改成功' : '上传成功');
        modalVisible.value = false;
        await loadTable();
        done();
      } else {
        proxy.$notification.error(res.msg);
        done(false);
      }
    } catch (error) {
      proxy.$notification.error(formatUploadError(error));
      done(false);
    } finally {
      isUploading.value = false;
      uploadPercent.value = 0;
      uploadStatusText.value = '';
    }
  });
};

const handleCancel = () => {
  modalVisible.value = false;
};

const downloadBlob = (blob, fileName) => {
  const url = window.URL.createObjectURL(new Blob([blob]));
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', fileName);
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
};

onMounted(async () => {
  applyRouteQuery();
  await loadCategoryOptions();
  await Promise.all([loadProjects(), loadContracts(), loadPayments(), loadAudits()]);
  if (queryForm.projectId) {
    await loadModalContracts(queryForm.projectId);
    await loadModalPayments(queryForm.projectId);
    await loadModalAudits(queryForm.projectId);
  }
  await loadTable();
});

watch(
  () => route.query,
  async () => {
    applyRouteQuery();
    await loadTable();
  }
);
</script>

<style scoped lang="scss">
.upload-field {
  width: 100%;
}

.upload-file-name {
  color: #1d2129;
  font-weight: 500;
}

.upload-tip,
.upload-status {
  margin-top: 8px;
  color: #86909c;
  font-size: 12px;
}

.hidden-file-input {
  display: none;
}

.action-group {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 4px 8px;
  min-width: 180px;
}

.action-item {
  min-width: 0;
}

.action-button {
  width: 100%;
  justify-content: center;
  padding-inline: 8px;
}

@media (max-width: 1200px) {
  .action-group {
    grid-template-columns: 1fr;
    min-width: 96px;
  }
}
</style>
