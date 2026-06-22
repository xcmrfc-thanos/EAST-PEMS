<template>
  <div class="project-page">
  <ProjectListLayout :query-model="queryForm" @search="handleQuery" @reset="handleReset">
    <template #query-first>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="projectId" label="所属项目">
          <a-select v-model="queryForm.projectId" placeholder="全部项目" allow-clear allow-search @change="handleProjectChange">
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
          <a-form-item field="batchNo" label="审计批次">
            <a-input v-model="queryForm.batchNo" placeholder="请输入审计批次" allow-clear @press-enter="handleQuery" />
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="auditDate" label="审计日期">
            <a-date-picker v-model="queryForm.auditDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" allow-clear />
          </a-form-item>
        </a-col>
      </a-row>
    </template>
    <template #toolbar>
      <a-space>
        <a-button type="primary" @click="handleAdd"><icon-plus /> 新增审计</a-button>
        <a-button @click="handleExport"><icon-download /> 导出</a-button>
      </a-space>
    </template>

    <a-table
        :columns="columns"
        :data="tableData"
        :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: currentPage, pageSize: pager.pageSize }"
        row-key="auditId"
        @page-change="handlePageChange"
        @page-size-change="handlePageSizeChange"
    >
      <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
      <template #contractId="{ record }">{{ contractLabel(record.contractId) }}</template>
        <template #auditAmount="{ record }">{{ formatMoney(record.auditAmount) }}</template>
        <template #invoiceAmount="{ record }">{{ formatMoney(record.invoiceAmount) }}</template>
        <template #paidAmount="{ record }">{{ formatMoney(record.paidAmount) }}</template>
        <template #action="{ record }">
          <a-space>
            <a-button type="text" @click="handleViewAttachments(record)"><icon-file /> 附件</a-button>
            <a-button type="text" @click="handleUpdate(record)"><icon-edit /> 修改</a-button>
            <a-popconfirm content="确认删除该审计记录吗？" @ok="handleDelete(record)">
              <a-button type="text" status="danger"><icon-delete /> 删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
  </ProjectListLayout>

    <a-modal
      v-model:visible="modalVisible"
      :title="modalForm.auditId ? '修改审计' : '新增审计'"
      :on-before-ok="handleSubmit"
      unmount-on-close
      width="820px"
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
            <a-form-item field="contractId" label="关联合同">
              <a-select v-model="modalForm.contractId" placeholder="请选择合同" allow-clear allow-search :disabled="!modalForm.projectId">
                <a-option v-for="item in modalContractOptions" :key="item.contractId" :value="item.contractId">
                  {{ item.name }}（{{ item.code || item.contractId }}）
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="batchNo" label="审计批次">
              <a-input v-model="modalForm.batchNo" placeholder="请输入审计批次" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="auditDate" label="审计日期">
              <a-date-picker v-model="modalForm.auditDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="auditAmount" label="审计金额">
              <a-input-number v-model="modalForm.auditAmount" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="invoiceAmount" label="开票金额">
              <a-input-number v-model="modalForm.invoiceAmount" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item field="paidAmount" label="已支付金额">
          <a-input-number v-model="modalForm.paidAmount" :min="0" :precision="2" style="width: 100%" />
        </a-form-item>

        <a-form-item label="审计资料">
          <InlineAttachmentList
            ref="attachmentListRef"
            :project-id="modalForm.projectId"
            :audit-id="modalForm.auditId"
            :contract-id="modalForm.contractId"
            :category="ATTACHMENT_CATEGORY_AUDIT"
            accept=".pdf,.jpg,.jpeg,.png,.doc,.docx,.xls,.xlsx"
            :ensure-context="ensureAuditContext"
          />
        </a-form-item>

        <a-form-item field="remark" label="备注">
          <a-textarea v-model="modalForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" placeholder="可选" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import ProjectListLayout from '@/components/ProjectListLayout.vue';
import InlineAttachmentList from '@/components/InlineAttachmentList.vue';
import { IconDelete, IconDownload, IconEdit, IconFile, IconPlus } from '@arco-design/web-vue/es/icon';
import { addAudit, exportAuditExcel, getAudit, removeAudit, updateAudit } from '@/api/project/audit';
import { getContract, getContractByProject } from '@/api/project/contract';
import { getProject } from '@/api/project/project';
import { ATTACHMENT_CATEGORY_AUDIT } from '@/constants/project';
import { amountRule } from '@/utils/form-rules';
import { bindAttachmentsAfterSave } from '@/utils/attachment';
import { nextAutoCode } from '@/utils/auto-code';

const { proxy } = getCurrentInstance();
const router = useRouter();
const route = useRoute();

const currentPage = ref(1);
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 10 });
const queryForm = reactive({ projectId: '', contractId: '', batchNo: '', auditDate: '' });
const modalForm = reactive({
  auditId: 0,
  projectId: '',
  contractId: '',
  batchNo: '',
  auditDate: '',
  auditAmount: 0,
  invoiceAmount: 0,
  paidAmount: 0,
  remark: '',
});

const modalVisible = ref(false);
const projectOptions = ref([]);
const contractOptions = ref([]);
const modalContractOptions = ref([]);
const attachmentListRef = ref(null);
const tableData = ref([]);

const columns = [
  { title: '审计ID', dataIndex: 'auditId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '审计批次', dataIndex: 'batchNo' },
  { title: '审计日期', dataIndex: 'auditDate' },
  { title: '审计金额', slotName: 'auditAmount' },
  { title: '开票金额', slotName: 'invoiceAmount' },
  { title: '已支付金额', slotName: 'paidAmount' },
  { title: '备注', dataIndex: 'remark' },
  { title: '操作', slotName: 'action' },
];

const rules = {
  projectId: [{ required: true, message: '请选择所属项目' }],
  contractId: [{ required: true, message: '请选择关联合同' }],
  auditDate: [{ required: true, message: '请选择审计日期' }],
  auditAmount: [amountRule('请输入审计金额')],
};

const formatMoney = (value) => `¥${Number(value || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
const projectLabel = (projectId) => {
  const item = projectOptions.value.find((row) => row.projectId === projectId);
  return item ? `${item.name}（${item.code || item.projectId}）` : projectId || '-';
};

const contractLabel = (contractId) => {
  const item = contractOptions.value.find((row) => row.contractId === contractId);
  return item ? `${item.name}（${item.code || item.contractId}）` : contractId || '-';
};

const queryValue = (value) => (Array.isArray(value) ? value[0] || '' : value || '');

const applyRouteQuery = () => {
  queryForm.projectId = queryValue(route.query.projectId);
  queryForm.contractId = queryValue(route.query.contractId);
  queryForm.batchNo = queryValue(route.query.batchNo);
  queryForm.auditDate = queryValue(route.query.auditDate);
  pager.pageIndex = 1;
  currentPage.value = 1;
};

const loadProjects = async () => {
  const res = await getProject({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    projectOptions.value = res.data.list || [];
  }
};

const loadContracts = async (projectId) => {
  if (!projectId) {
    const res = await getContract({ pageIndex: 1, pageSize: 9999 });
    if (res.code === 200) {
      contractOptions.value = res.data.list || [];
    }
    return;
  }
  const res = await getContractByProject(projectId);
  if (res.code === 200) {
    contractOptions.value = res.data || [];
  }
};

const loadModalContracts = async (projectId) => {
  if (!projectId) {
    modalContractOptions.value = [];
    return;
  }
  const res = await getContractByProject(projectId);
  if (res.code === 200) {
    modalContractOptions.value = res.data || [];
  }
};

const loadTable = async () => {
  const res = await getAudit({ ...pager, ...queryForm });
  if (res.code === 200) {
    tableData.value = res.data.list || [];
    pager.count = res.data.count || 0;
    pager.pageIndex = res.data.pageIndex || pager.pageIndex;
    pager.pageSize = res.data.pageSize || pager.pageSize;
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleProjectChange = async () => {
  queryForm.contractId = '';
  await loadContracts(queryForm.projectId);
};

const handleQuery = async () => {
  pager.pageIndex = 1;
  currentPage.value = 1;
  await loadTable();
};

const handleReset = async () => {
  queryForm.projectId = '';
  queryForm.contractId = '';
  queryForm.batchNo = '';
  queryForm.auditDate = '';
  contractOptions.value = [];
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
    auditId: 0,
    projectId: '',
    contractId: '',
    batchNo: nextAutoCode('SJ'),
    auditDate: '',
    auditAmount: 0,
    invoiceAmount: 0,
    paidAmount: 0,
    remark: '',
  });
  modalContractOptions.value = [];
  attachmentListRef.value?.clearFiles();
};

/**
 * 上传审计资料前要求已选择项目。
 */
const ensureAuditContext = async () => {
  if (modalForm.projectId) {
    return modalForm.projectId;
  }
  proxy.$message.warning('请先选择所属项目');
  throw new Error('no project');
};

const handleAdd = () => {
  resetModalForm();
  modalVisible.value = true;
};

const handleModalProjectChange = async (projectId) => {
  modalForm.contractId = '';
  await loadModalContracts(projectId);
};

const handleUpdate = async (record) => {
  modalVisible.value = true;
  await loadModalContracts(record.projectId);
  Object.assign(modalForm, {
    auditId: record.auditId,
    projectId: record.projectId,
    contractId: record.contractId || '',
    batchNo: record.batchNo || '',
    auditDate: record.auditDate || '',
    auditAmount: record.auditAmount || 0,
    invoiceAmount: record.invoiceAmount || 0,
    paidAmount: record.paidAmount || 0,
    remark: record.remark || '',
  });
};

const handleViewAttachments = (record) => {
  router.push({
    path: '/project-attachments',
    query: {
      projectId: record.projectId,
      auditId: record.auditId,
    },
  });
};

const handleDelete = async (record) => {
  const res = await removeAudit({ id: record.auditId });
  if (res.code === 200) {
    proxy.$notification.success('删除成功');
    await loadTable();
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleCancel = () => {
  modalVisible.value = false;
};

const handleSubmit = (done) => {
  proxy.$refs.modalFormRef.validate(async (errors) => {
    if (errors) {
      proxy.$message.error('表单校验失败');
      done(false);
      return;
    }
    const isNew = !modalForm.auditId;
    const api = modalForm.auditId ? updateAudit : addAudit;
    const res = await api(modalForm);
    if (res.code === 200) {
      const auditId = modalForm.auditId || res.data;
      if (isNew) {
        modalForm.auditId = auditId;
      }
      const filePaths = attachmentListRef.value?.getFilePaths?.() || [];
      if (filePaths.length && modalForm.projectId && auditId) {
        await bindAttachmentsAfterSave({
          projectId: modalForm.projectId,
          filePaths,
          auditId,
        });
      }
      proxy.$notification.success(isNew ? '新增成功' : '修改成功');
      modalVisible.value = false;
      await loadTable();
      done();
    } else {
      proxy.$notification.error(res.msg);
      done(false);
    }
  });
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

const handleExport = async () => {
  const blob = await exportAuditExcel(queryForm);
  downloadBlob(blob, `工程审计_${new Date().toISOString().slice(0, 10)}.xlsx`);
};

onMounted(async () => {
  applyRouteQuery();
  await Promise.all([loadProjects(), loadContracts(queryForm.projectId)]);
  await loadTable();
});
</script>
