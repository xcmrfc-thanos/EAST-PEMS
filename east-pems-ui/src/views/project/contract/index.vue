<template>
  <div class="project-page">
  <ProjectListLayout :query-model="queryForm" @search="handleQuery" @reset="handleReset">
    <template #query-first>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="projectId" label="项目ID">
          <a-input v-model="queryForm.projectId" placeholder="请输入项目ID" @press-enter="handleQuery" />
        </a-form-item>
      </a-col>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="name" label="合同名称">
          <a-input v-model="queryForm.name" placeholder="请输入合同名称" @press-enter="handleQuery" />
        </a-form-item>
      </a-col>
    </template>
    <template #query-more>
      <a-row :gutter="16" class="query-row-more">
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="type" label="合同类型">
            <a-select v-model="queryForm.type" placeholder="请选择合同类型" allow-clear allow-search>
              <a-option v-for="item in typeOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>
    </template>
    <template #toolbar>
      <a-space>
        <a-button type="primary" @click="handleAdd"><icon-plus /> 新增合同</a-button>
        <a-button @click="handleExport"><icon-download /> 导出</a-button>
      </a-space>
    </template>

    <a-table
      :columns="columns"
      :data="tableData"
      :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: currentPage }"
      row-key="contractId"
      @page-change="handlePageChange"
      @page-size-change="handlePageSizeChange"
    >
      <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
      <template #amount="{ record }">{{ formatMoney(record.amount) }}</template>
      <template #paidAmount="{ record }">{{ formatMoney(record.paidAmount) }}</template>
      <template #remainAmount="{ record }">{{ formatMoney(record.remainAmount) }}</template>
      <template #payRatio="{ record }">{{ Number(record.payRatio || 0).toFixed(2) }}%</template>
      <template #action="{ record }">
        <a-space>
          <a-button type="text" @click="handleUpdate(record)"><icon-edit /> 修改</a-button>
          <a-popconfirm content="确认删除该合同吗？" @ok="handleDelete(record)">
            <a-button type="text" status="danger"><icon-delete /> 删除</a-button>
          </a-popconfirm>
        </a-space>
      </template>
    </a-table>
  </ProjectListLayout>

  <a-modal
    v-model:visible="modalVisible"
    :title="modalForm.contractId ? '修改合同' : '新增合同'"
    :on-before-ok="handleSubmit"
    unmount-on-close
    width="760px"
    @cancel="handleCancel"
  >
    <a-form ref="modalFormRef" :model="modalForm" :rules="rules" auto-label-width>
      <a-row :gutter="16">
        <a-col :span="12">
          <a-form-item field="projectId" label="所属项目">
            <a-select v-model="modalForm.projectId" placeholder="请选择项目" allow-search allow-clear @change="handleProjectChange">
              <a-option v-for="item in projectOptions" :key="item.projectId" :value="item.projectId">
                {{ item.name }}（{{ item.code || item.projectId }}）
              </a-option>
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item field="type" label="合同类型">
            <a-select v-model="modalForm.type" placeholder="请选择合同类型" allow-clear allow-search allow-create>
              <a-option v-for="item in typeOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>
      <a-row :gutter="16">
        <a-col :span="12">
          <a-form-item field="code" label="合同编号">
            <a-input v-model="modalForm.code" placeholder="请输入合同编号" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item field="name" label="合同名称">
            <a-input v-model="modalForm.name" placeholder="请输入合同名称" />
          </a-form-item>
        </a-col>
      </a-row>
      <a-row :gutter="16">
        <a-col :span="12">
          <a-form-item field="partyA" label="签约甲方">
            <a-select v-model="modalForm.partyA" placeholder="请选择或输入甲方" allow-clear allow-search allow-create>
              <a-option v-for="item in orgOptions" :key="`partyA-${item.value}`" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item field="partyB" label="签约乙方">
            <a-select v-model="modalForm.partyB" placeholder="请选择或输入乙方" allow-clear allow-search allow-create>
              <a-option v-for="item in orgOptions" :key="`partyB-${item.value}`" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
      </a-row>
      <a-row :gutter="16">
        <a-col :span="12">
          <a-form-item field="signDate" label="签约日期">
            <a-date-picker v-model="modalForm.signDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item field="amount" label="合同总价">
            <a-input-number v-model="modalForm.amount" :min="0" :precision="2" style="width: 100%" />
          </a-form-item>
        </a-col>
      </a-row>
      <a-row :gutter="16">
        <a-col :span="12">
          <a-form-item field="warrantyAmount" label="质保金额">
            <a-input-number v-model="modalForm.warrantyAmount" :min="0" :precision="2" style="width: 100%" />
          </a-form-item>
        </a-col>
        <a-col :span="12">
          <a-form-item field="warrantyDate" label="质保到期">
            <a-date-picker v-model="modalForm.warrantyDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
          </a-form-item>
        </a-col>
      </a-row>
      <a-form-item field="payTerms" label="付款节点">
        <a-textarea v-model="modalForm.payTerms" :auto-size="{ minRows: 2, maxRows: 4 }" placeholder="付款节点说明" />
      </a-form-item>
      <a-form-item field="filePath" label="合同附件">
        <a-select v-model="modalForm.filePath" placeholder="请选择已上传附件" allow-clear allow-search>
          <a-option v-for="item in attachmentOptions" :key="item.attachmentId" :value="item.filePath">
            {{ item.fileName }}（{{ item.category }}）
          </a-option>
        </a-select>
      </a-form-item>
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
import { IconDelete, IconDownload, IconEdit, IconPlus } from '@arco-design/web-vue/es/icon';
import { optionselect as getDictDataOptionselect } from '@/api/admin/sys-dict-data';
import { addContract, exportContractExcel, getContract, removeContract, updateContract } from '@/api/project/contract';
import { getAttachment } from '@/api/project/attachment';
import { getProject } from '@/api/project/project';
import { CONTRACT_TYPE_DICT_TYPE, PROJECT_ORG_DICT_TYPE } from '@/constants/project';
import { nextAutoCode } from '@/utils/auto-code';
import { normalizeDictOptions } from '@/utils/dict';

const { proxy } = getCurrentInstance();
const currentPage = ref(1);
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 10 });
const queryForm = reactive({ projectId: '', name: '', type: '' });
const modalForm = reactive({
  contractId: 0,
  projectId: '',
  code: '',
  name: '',
  type: '',
  partyA: '',
  partyB: '',
  signDate: '',
  amount: 0,
  paidAmount: 0,
  remainAmount: 0,
  payRatio: 0,
  warrantyAmount: 0,
  warrantyDate: '',
  payTerms: '',
  filePath: '',
  remark: '',
});
const modalVisible = ref(false);
const projectOptions = ref([]);
const typeOptions = ref([]);
const orgOptions = ref([]);
const attachmentOptions = ref([]);
const tableData = ref([]);
const columns = [
  { title: '合同ID', dataIndex: 'contractId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '合同编号', dataIndex: 'code' },
  { title: '合同名称', dataIndex: 'name' },
  { title: '合同类型', dataIndex: 'type' },
  { title: '合同总价', slotName: 'amount' },
  { title: '累计已付', slotName: 'paidAmount' },
  { title: '剩余未付', slotName: 'remainAmount' },
  { title: '支付比例', slotName: 'payRatio' },
  { title: '操作', slotName: 'action' },
];
const rules = {
  projectId: [{ required: true, message: '请选择所属项目' }],
  name: [{ required: true, message: '请输入合同名称' }],
  amount: [{ required: true, message: '请输入合同总价' }],
};

const formatMoney = (value) => `¥${Number(value || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
const projectLabel = (projectId) => {
  const item = projectOptions.value.find((row) => row.projectId === projectId);
  return item ? `${item.name}（${item.code || item.projectId}）` : projectId || '-';
};

const loadProjects = async () => {
  const res = await getProject({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    projectOptions.value = res.data.list || [];
  }
};

const loadTypeOptions = async () => {
  const res = await getDictDataOptionselect({ dictType: CONTRACT_TYPE_DICT_TYPE });
  if (res.code === 200) {
    typeOptions.value = normalizeDictOptions(res.data);
  }
};

const loadOrgOptions = async () => {
  const res = await getDictDataOptionselect({ dictType: PROJECT_ORG_DICT_TYPE });
  if (res.code === 200) {
    orgOptions.value = normalizeDictOptions(res.data);
  }
};

const loadAttachments = async (projectId) => {
  if (!projectId) {
    attachmentOptions.value = [];
    return;
  }
  const res = await getAttachment({ pageIndex: 1, pageSize: 9999, projectId });
  if (res.code === 200) {
    attachmentOptions.value = res.data.list || [];
  }
};

const loadTable = async () => {
  const res = await getContract({ ...pager, ...queryForm });
  if (res.code === 200) {
    tableData.value = res.data.list || [];
    pager.count = res.data.count || 0;
    pager.pageIndex = res.data.pageIndex || pager.pageIndex;
    pager.pageSize = res.data.pageSize || pager.pageSize;
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleProjectChange = async (projectId) => {
  const project = projectOptions.value.find((row) => row.projectId === projectId);
  if (project?.partyA) {
    modalForm.partyA = project.partyA;
  }
  await loadAttachments(projectId);
};

const handleQuery = async () => {
  pager.pageIndex = 1;
  currentPage.value = 1;
  await loadTable();
};

const handleReset = async () => {
  queryForm.projectId = '';
  queryForm.name = '';
  queryForm.type = '';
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
    contractId: 0,
    projectId: '',
    code: nextAutoCode('HT'),
    name: '',
    type: '',
    partyA: '',
    partyB: '',
    signDate: '',
    amount: 0,
    paidAmount: 0,
    remainAmount: 0,
    payRatio: 0,
    warrantyAmount: 0,
    warrantyDate: '',
    payTerms: '',
    filePath: '',
    remark: '',
  });
  attachmentOptions.value = [];
};

const handleAdd = () => {
  resetModalForm();
  modalVisible.value = true;
};

const handleUpdate = async (record) => {
  Object.assign(modalForm, record);
  modalVisible.value = true;
  await loadAttachments(record.projectId);
};

const handleDelete = async (record) => {
  const res = await removeContract({ id: record.contractId });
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
    const api = modalForm.contractId ? updateContract : addContract;
    const res = await api(modalForm);
    if (res.code === 200) {
      proxy.$notification.success(modalForm.contractId ? '修改成功' : '新增成功');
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
  const blob = await exportContractExcel(queryForm);
  downloadBlob(blob, `合同台账_${new Date().toISOString().slice(0, 10)}.xlsx`);
};

onMounted(async () => {
  await loadProjects();
  await Promise.all([loadTypeOptions(), loadOrgOptions()]);
  await loadTable();
});
</script>

