<template>
  <div class="project-page">
  <ProjectListLayout :query-model="queryForm" @search="handleQuery" @reset="handleReset">
    <template #query-first>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="projectId" label="项目ID">
          <a-input v-model="queryForm.projectId" placeholder="请输入项目ID" @press-enter="handleQuery" @change="handleProjectChange" />
        </a-form-item>
      </a-col>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="contractId" label="合同ID">
          <a-select v-model="queryForm.contractId" placeholder="请选择合同" allow-clear>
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
          <a-form-item field="payDate" label="支付日期">
            <a-date-picker v-model="queryForm.payDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" allow-clear />
          </a-form-item>
        </a-col>
      </a-row>
    </template>
    <template #toolbar>
      <a-space>
        <a-button type="primary" @click="handleAdd"><icon-plus /> 新增支付</a-button>
        <a-button @click="handleExport"><icon-download /> 导出</a-button>
      </a-space>
    </template>

    <a-table
      :columns="columns"
      :data="tableData"
        :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: currentPage, pageSize: pager.pageSize }"
        row-key="paymentId"
        @page-change="handlePageChange"
        @page-size-change="handlePageSizeChange"
    >
      <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
      <template #contractId="{ record }">{{ contractLabel(record.contractId) }}</template>
      <template #applyAmount="{ record }">{{ formatMoney(record.applyAmount) }}</template>
      <template #amount="{ record }">{{ formatMoney(record.amount) }}</template>
      <template #invoiceAmount="{ record }">{{ formatMoney(record.invoiceAmount) }}</template>
        <template #action="{ record }">
          <a-space>
            <a-button type="text" @click="handleUpdate(record)"><icon-edit /> 修改</a-button>
            <a-popconfirm content="确认删除该支付记录吗？" @ok="handleDelete(record)">
              <a-button type="text" status="danger"><icon-delete /> 删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
  </ProjectListLayout>

    <a-modal
      v-model:visible="modalVisible"
      :title="modalForm.paymentId ? '修改支付' : '新增支付'"
      :on-before-ok="handleSubmit"
      unmount-on-close
      width="760px"
      @cancel="handleCancel"
    >
      <a-form ref="modalFormRef" :model="modalForm" :rules="rules" auto-label-width>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="projectId" label="所属项目">
              <a-select v-model="modalForm.projectId" placeholder="请选择项目" allow-search allow-clear @change="loadContractsForModal">
                <a-option v-for="item in projectOptions" :key="item.projectId" :value="item.projectId">
                  {{ item.name }}（{{ item.code || item.projectId }}）
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="contractId" label="关联合同">
              <a-select v-model="modalForm.contractId" placeholder="请选择合同" allow-search allow-clear>
                <a-option v-for="item in modalContractOptions" :key="item.contractId" :value="item.contractId">
                  {{ item.name }}（{{ item.code || item.contractId }}）
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="batchNo" label="支付批次">
              <a-input v-model="modalForm.batchNo" placeholder="请输入支付批次" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="payDate" label="支付日期">
              <a-date-picker v-model="modalForm.payDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="applyAmount" label="本次申请金额">
              <a-input-number v-model="modalForm.applyAmount" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="amount" label="本次支付金额">
              <a-input-number v-model="modalForm.amount" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="invoiceAmount" label="发票金额">
              <a-input-number v-model="modalForm.invoiceAmount" :min="0" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="invoiceNo" label="发票编号">
              <a-input v-model="modalForm.invoiceNo" placeholder="请输入发票编号" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="24">
            <a-form-item field="voucherPath" label="支付凭证">
              <InlineAttachmentField
                v-model="modalForm.voucherPath"
                :project-id="modalForm.projectId"
                :contract-id="modalForm.contractId"
                :payment-id="modalForm.paymentId"
                :category="ATTACHMENT_CATEGORY_PAYMENT"
                accept=".pdf,.jpg,.jpeg,.png"
                :ensure-context="ensureProjectSelected"
              />
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item field="remark" label="备注">
          <a-textarea v-model="modalForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref } from 'vue';
import ProjectListLayout from '@/components/ProjectListLayout.vue';
import InlineAttachmentField from '@/components/InlineAttachmentField.vue';
import { IconDelete, IconDownload, IconEdit, IconPlus } from '@arco-design/web-vue/es/icon';
import { addPayment, exportPaymentExcel, getPayment, removePayment, updatePayment } from '@/api/project/payment';
import { getContractByProject } from '@/api/project/contract';
import { getProject } from '@/api/project/project';
import { ATTACHMENT_CATEGORY_PAYMENT } from '@/constants/project';
import { amountRule } from '@/utils/form-rules';
import { bindAttachmentAfterSave } from '@/utils/attachment';
import { nextAutoCode } from '@/utils/auto-code';

const { proxy } = getCurrentInstance();
const currentPage = ref(1);
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 10 });
const queryForm = reactive({ projectId: '', contractId: '', payDate: '' });
const modalForm = reactive({
  paymentId: 0,
  projectId: '',
  contractId: '',
  batchNo: '',
  payDate: '',
  applyAmount: 0,
  amount: 0,
  invoiceNo: '',
  invoiceAmount: 0,
  voucherPath: '',
  remark: '',
});
const modalVisible = ref(false);
const projectOptions = ref([]);
const contractOptions = ref([]);
const modalContractOptions = ref([]);
const tableData = ref([]);
const columns = [
  { title: '支付ID', dataIndex: 'paymentId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '批次', dataIndex: 'batchNo' },
  { title: '支付日期', dataIndex: 'payDate' },
  { title: '本次申请金额', slotName: 'applyAmount' },
  { title: '本次支付', slotName: 'amount' },
  { title: '发票编号', dataIndex: 'invoiceNo' },
  { title: '发票金额', slotName: 'invoiceAmount' },
  { title: '操作', slotName: 'action' },
];
const rules = {
  projectId: [{ required: true, message: '请选择所属项目' }],
  contractId: [{ required: true, message: '请选择关联合同' }],
  payDate: [{ required: true, message: '请输入支付日期' }],
  applyAmount: [amountRule('请输入本次申请金额')],
  amount: [amountRule('请输入支付金额')],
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

const loadProjects = async () => {
  const res = await getProject({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    projectOptions.value = res.data.list || [];
  }
};

const loadContracts = async (projectId) => {
  if (!projectId) {
    contractOptions.value = [];
    return;
  }
  const res = await getContractByProject(projectId);
  if (res.code === 200) {
    contractOptions.value = res.data || [];
  }
};

const loadContractsForModal = async (projectId) => {
  if (!projectId) {
    modalContractOptions.value = [];
    return;
  }
  const res = await getContractByProject(projectId);
  if (res.code === 200) {
    modalContractOptions.value = res.data || [];
  }
};

/**
 * 上传支付凭证前校验已选项目。
 */
const ensureProjectSelected = async () => {
  if (modalForm.projectId) {
    return modalForm.projectId;
  }
  proxy.$message.warning('请先选择所属项目');
  throw new Error('no project');
};

const loadTable = async () => {
  const res = await getPayment({ ...pager, ...queryForm });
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
  queryForm.payDate = '';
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
    paymentId: 0,
    projectId: '',
    contractId: '',
    batchNo: nextAutoCode('ZF'),
    payDate: '',
    applyAmount: 0,
    amount: 0,
    invoiceNo: '',
    invoiceAmount: 0,
    voucherPath: '',
    remark: '',
  });
  modalContractOptions.value = [];
};

const handleAdd = () => {
  resetModalForm();
  modalVisible.value = true;
};

const handleUpdate = async (record) => {
  modalVisible.value = true;
  Object.assign(modalForm, record);
  await loadContractsForModal(record.projectId);
};

const handleDelete = async (record) => {
  const res = await removePayment({ id: record.paymentId });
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
  proxy.$refs.modalFormRef.validate(async (valid) => {
    if (valid) {
      proxy.$message.error('表单校验失败');
      done(false);
      return;
    }
    const isNew = !modalForm.paymentId;
    const api = modalForm.paymentId ? updatePayment : addPayment;
    const res = await api(modalForm);
    if (res.code === 200) {
      const paymentId = modalForm.paymentId || res.data;
      if (isNew) {
        modalForm.paymentId = paymentId;
      }
      if (modalForm.voucherPath && modalForm.projectId && paymentId) {
        await bindAttachmentAfterSave({
          projectId: modalForm.projectId,
          filePath: modalForm.voucherPath,
          paymentId,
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
  const blob = await exportPaymentExcel(queryForm);
  downloadBlob(blob, `支付流水_${new Date().toISOString().slice(0, 10)}.xlsx`);
};

onMounted(async () => {
  await loadProjects();
  await loadTable();
});
</script>
