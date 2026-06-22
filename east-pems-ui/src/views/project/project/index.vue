<template>
  <div class="project-page">
  <ProjectListLayout :query-model="queryForm" @search="handleQuery" @reset="handleReset">
    <template #query-first>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="code" label="项目编号">
          <a-input v-model="queryForm.code" placeholder="请输入项目编号" @press-enter="handleQuery" />
        </a-form-item>
      </a-col>
      <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
        <a-form-item field="name" label="项目名称">
          <a-input v-model="queryForm.name" placeholder="请输入项目名称" @press-enter="handleQuery" />
        </a-form-item>
      </a-col>
    </template>
    <template #query-more>
      <a-row :gutter="16" class="query-row-more">
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="status" label="工程状态">
            <a-select v-model="queryForm.status" placeholder="全部状态" allow-clear>
              <a-option v-for="item in statusOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
            </a-select>
          </a-form-item>
        </a-col>
        <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
          <a-form-item field="manager" label="负责人">
            <a-input v-model="queryForm.manager" placeholder="请输入负责人" @press-enter="handleQuery" />
          </a-form-item>
        </a-col>
      </a-row>
    </template>
    <template #toolbar>
      <a-space>
        <a-button type="primary" @click="handleAdd"><icon-plus /> 新增工程</a-button>
        <a-button @click="handleExport"><icon-download /> 导出</a-button>
      </a-space>
    </template>

    <a-table
        :columns="columns"
        :data="tableData"
        :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: currentPage, pageSize: pager.pageSize }"
        row-key="projectId"
        @page-change="handlePageChange"
        @page-size-change="handlePageSizeChange"
      >
        <template #status="{ record }">
          <a-tag :color="statusColor(record.status)">{{ statusLabel(record.status) }}</a-tag>
        </template>
        <template #budget="{ record }">
          {{ formatMoney(record.budget) }}
        </template>
        <template #action="{ record }">
          <a-space>
            <a-button type="text" @click="handleDetail(record)"><icon-eye /> 详情</a-button>
            <a-button type="text" @click="handleUpdate(record)"><icon-edit /> 修改</a-button>
            <a-popconfirm content="确认删除该工程吗？" @ok="handleDelete(record)">
              <a-button type="text" status="danger"><icon-delete /> 删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table>
  </ProjectListLayout>

    <a-modal v-model:visible="modalVisible" :title="modalForm.projectId ? '修改工程' : '新增工程'" :on-before-ok="handleSubmit" unmount-on-close width="900px" @cancel="handleCancel">
      <a-form ref="modalFormRef" :model="modalForm" :rules="rules" auto-label-width>
        <a-row :gutter="16">
          <a-col :span="12"><a-form-item field="code" label="项目编号"><a-input v-model="modalForm.code" /></a-form-item></a-col>
          <a-col :span="12"><a-form-item field="name" label="项目名称"><a-input v-model="modalForm.name" /></a-form-item></a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="category" label="工程类型">
              <a-input v-model="modalForm.category" placeholder="请输入工程类型，如市政、房建" allow-clear />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="status" label="工程状态">
              <a-select v-model="modalForm.status" placeholder="请选择状态">
                <a-option v-for="item in statusOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="partyA" label="建设单位">
              <OrgNameSelect v-model="modalForm.partyA" placeholder="输入单位名称搜索，或直接输入" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="partyB" label="施工单位">
              <OrgNameSelect v-model="modalForm.partyB" placeholder="输入单位名称搜索，或直接输入" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="supervisor" label="监理单位">
              <OrgNameSelect v-model="modalForm.supervisor" placeholder="输入单位名称搜索，或直接输入" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="designer" label="设计单位">
              <OrgNameSelect v-model="modalForm.designer" placeholder="输入单位名称搜索，或直接输入" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12"><a-form-item field="manager" label="负责人"><a-input v-model="modalForm.manager" /></a-form-item></a-col>
          <a-col :span="12"><a-form-item field="phone" label="联系电话"><a-input v-model="modalForm.phone" /></a-form-item></a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="startDate" label="计划开始">
              <a-date-picker v-model="modalForm.startDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="endDate" label="计划结束">
              <a-date-picker v-model="modalForm.endDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12"><a-form-item field="budget" label="总预算"><a-input-number v-model="modalForm.budget" :min="0" :precision="2" style="width: 100%" /></a-form-item></a-col>
          <a-col :span="12"><a-form-item field="recordNo" label="备案编号"><a-input v-model="modalForm.recordNo" /></a-form-item></a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="recordDate" label="备案日期">
              <a-date-picker v-model="modalForm.recordDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12"></a-col>
        </a-row>
        <a-form-item field="address" label="项目地址"><a-input v-model="modalForm.address" /></a-form-item>
        <a-form-item label="立项资料">
          <InlineAttachmentField
            v-model="projectAttachmentPath"
            :project-id="modalForm.projectId"
            :category="ATTACHMENT_CATEGORY_PROJECT"
            accept=".pdf,.doc,.docx,.jpg,.jpeg,.png,.xls,.xlsx"
            :ensure-context="ensureProjectSaved"
            @context-ready="handleProjectContextReady"
          />
        </a-form-item>
        <a-form-item field="remark" label="备注"><a-textarea v-model="modalForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" /></a-form-item>
      </a-form>
    </a-modal>

    <a-drawer v-model:visible="detailVisible" width="980px" unmount-on-close title="工程详情">
      <a-spin :loading="detailLoading" style="width: 100%">
        <template v-if="detailData.project">
          <a-descriptions :column="2" bordered size="small" class="detail-desc">
            <a-descriptions-item label="项目编号">{{ detailData.project.code }}</a-descriptions-item>
            <a-descriptions-item label="项目名称">{{ detailData.project.name }}</a-descriptions-item>
            <a-descriptions-item label="工程状态"><a-tag :color="statusColor(detailData.project.status)">{{ statusLabel(detailData.project.status) }}</a-tag></a-descriptions-item>
            <a-descriptions-item label="负责人">{{ detailData.project.manager }}</a-descriptions-item>
            <a-descriptions-item label="总合同额">{{ formatMoney(detailData.contractAmount) }}</a-descriptions-item>
            <a-descriptions-item label="累计已付">{{ formatMoney(detailData.paidAmount) }}</a-descriptions-item>
            <a-descriptions-item label="剩余未付">{{ formatMoney(detailData.remainAmount) }}</a-descriptions-item>
            <a-descriptions-item label="审计数量">{{ detailData.auditCount || 0 }}</a-descriptions-item>
            <a-descriptions-item label="附件数量">{{ detailData.attachmentCount || 0 }}</a-descriptions-item>
            <a-descriptions-item label="进度记录">{{ detailData.progressCount || 0 }}</a-descriptions-item>
          </a-descriptions>

          <a-tabs v-model:activeKey="activeTab" class="detail-tabs">
            <a-tab-pane key="contracts" title="合同">
              <a-table :columns="contractColumns" :data="detailData.contracts || []" row-key="contractId" :pagination="false" size="small">
                <template #projectId="{ record }">{{ detailProjectLabel(record.projectId) }}</template>
                <template #amount="{ record }">{{ formatMoney(record.amount) }}</template>
                <template #paidAmount="{ record }">{{ formatMoney(record.paidAmount) }}</template>
                <template #remainAmount="{ record }">{{ formatMoney(record.remainAmount) }}</template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="payments" title="支付">
              <a-table :columns="paymentColumns" :data="detailData.payments || []" row-key="paymentId" :pagination="false" size="small">
                <template #projectId="{ record }">{{ detailProjectLabel(record.projectId) }}</template>
                <template #contractId="{ record }">{{ detailContractLabel(record.contractId) }}</template>
                <template #applyAmount="{ record }">{{ formatMoney(record.applyAmount) }}</template>
                <template #amount="{ record }">{{ formatMoney(record.amount) }}</template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="audits" title="审计">
              <a-table :columns="auditColumns" :data="detailData.audits || []" row-key="auditId" :pagination="false" size="small">
                <template #projectId="{ record }">{{ detailProjectLabel(record.projectId) }}</template>
                <template #contractId="{ record }">{{ detailContractLabel(record.contractId) }}</template>
                <template #auditAmount="{ record }">{{ formatMoney(record.auditAmount) }}</template>
                <template #invoiceAmount="{ record }">{{ formatMoney(record.invoiceAmount) }}</template>
                <template #paidAmount="{ record }">{{ formatMoney(record.paidAmount) }}</template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="attachments" title="附件">
              <a-table :columns="attachmentColumns" :data="detailData.attachments || []" row-key="attachmentId" :pagination="false" size="small">
                <template #projectId="{ record }">{{ detailProjectLabel(record.projectId) }}</template>
                <template #contractId="{ record }">{{ detailContractLabel(record.contractId) }}</template>
                <template #createdAt="{ record }">{{ formatDate(record.createdAt) }}</template>
              </a-table>
            </a-tab-pane>
            <a-tab-pane key="progresses" title="进度">
              <a-space style="margin-bottom: 12px">
                <a-button type="primary" @click="handleAddProgress"><icon-plus /> 新增进度</a-button>
              </a-space>
              <a-table :columns="progressColumns" :data="detailData.progresses || []" row-key="progressId" :pagination="false" size="small">
                <template #percent="{ record }">{{ Number(record.percent || 0).toFixed(2) }}%</template>
                <template #recordDate="{ record }">{{ formatDate(record.recordDate) }}</template>
                <template #action="{ record }">
                  <a-space>
                    <a-button type="text" @click="handleUpdateProgress(record)"><icon-edit /> 修改</a-button>
                    <a-popconfirm content="确认删除该进度记录吗？" @ok="handleDeleteProgress(record)">
                      <a-button type="text" status="danger"><icon-delete /> 删除</a-button>
                    </a-popconfirm>
                  </a-space>
                </template>
              </a-table>
            </a-tab-pane>
          </a-tabs>
        </template>
      </a-spin>
    </a-drawer>

    <a-modal v-model:visible="progressModalVisible" :title="progressModalForm.progressId ? '修改进度' : '新增进度'" :on-before-ok="handleProgressSubmit" unmount-on-close width="760px" @cancel="handleProgressCancel">
      <a-form ref="progressFormRef" :model="progressModalForm" :rules="progressRules" auto-label-width>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="stage" label="进度阶段">
              <a-input v-model="progressModalForm.stage" placeholder="如：立项、施工、验收" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="percent" label="完成百分比">
              <a-input-number v-model="progressModalForm.percent" :min="0" :max="100" :precision="2" style="width: 100%" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-row :gutter="16">
          <a-col :span="12">
            <a-form-item field="recordDate" label="记录日期">
              <a-date-picker v-model="progressModalForm.recordDate" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 100%" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="delayReason" label="延期原因">
              <a-input v-model="progressModalForm.delayReason" placeholder="可选" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item field="siteIssue" label="现场问题">
          <a-textarea v-model="progressModalForm.siteIssue" :auto-size="{ minRows: 2, maxRows: 4 }" />
        </a-form-item>
        <a-form-item field="rectifyRecord" label="整改记录">
          <a-textarea v-model="progressModalForm.rectifyRecord" :auto-size="{ minRows: 2, maxRows: 4 }" />
        </a-form-item>
        <a-form-item field="remark" label="备注">
          <a-textarea v-model="progressModalForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import ProjectListLayout from '@/components/ProjectListLayout.vue';
import OrgNameSelect from '@/components/OrgNameSelect.vue';
import InlineAttachmentField from '@/components/InlineAttachmentField.vue';
import { IconDelete, IconDownload, IconEdit, IconEye, IconPlus } from '@arco-design/web-vue/es/icon';
import { optionselect as getDictDataOptionselect } from '@/api/admin/sys-dict-data';
import { addProject, exportProjectExcel, getProject, getProjectSummary, removeProject, updateProject } from '@/api/project/project';
import { addProgress, removeProgress, updateProgress } from '@/api/project/progress';
import {
  ATTACHMENT_CATEGORY_PROJECT,
  PROJECT_STATUS_COLORS,
  PROJECT_STATUS_DICT_TYPE,
} from '@/constants/project';
import { nextAutoCode } from '@/utils/auto-code';
import { getDictLabel, normalizeDictOptions } from '@/utils/dict';

const { proxy } = getCurrentInstance();
const route = useRoute();
const currentPage = ref(1);
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 10 });
const queryForm = reactive({ code: '', name: '', status: '', manager: '' });
const modalForm = reactive({
  projectId: 0,
  code: '',
  name: '',
  category: '',
  status: '',
  partyA: '',
  partyB: '',
  supervisor: '',
  designer: '',
  address: '',
  manager: '',
  phone: '',
  budget: 0,
  startDate: '',
  endDate: '',
  recordNo: '',
  recordDate: '',
  remark: '',
});
const modalVisible = ref(false);
const detailVisible = ref(false);
const detailLoading = ref(false);
const activeTab = ref('contracts');
const tableData = ref([]);
const detailData = ref({});
const currentDetailProjectId = ref(0);
const progressModalVisible = ref(false);
const statusOptions = ref([]);
const projectAttachmentPath = ref('');
const progressModalForm = reactive({
  progressId: 0,
  projectId: 0,
  stage: '',
  percent: 0,
  recordDate: '',
  delayReason: '',
  siteIssue: '',
  rectifyRecord: '',
  remark: '',
});
const columns = [
  { title: '项目ID', dataIndex: 'projectId' },
  { title: '项目编号', dataIndex: 'code' },
  { title: '项目名称', dataIndex: 'name' },
  { title: '工程状态', slotName: 'status' },
  { title: '负责人', dataIndex: 'manager' },
  { title: '总预算', slotName: 'budget' },
  { title: '操作', slotName: 'action' },
];
const contractColumns = [
  { title: '所属项目', slotName: 'projectId' },
  { title: '合同名称', dataIndex: 'name' },
  { title: '合同类型', dataIndex: 'type' },
  { title: '总价', slotName: 'amount' },
  { title: '已付', slotName: 'paidAmount' },
  { title: '剩余', slotName: 'remainAmount' },
];
const paymentColumns = [
  { title: '支付ID', dataIndex: 'paymentId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '批次', dataIndex: 'batchNo' },
  { title: '支付日期', dataIndex: 'payDate' },
  { title: '申请金额', slotName: 'applyAmount' },
  { title: '金额', slotName: 'amount' },
  { title: '发票编号', dataIndex: 'invoiceNo' },
];
const auditColumns = [
  { title: '审计ID', dataIndex: 'auditId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '批次', dataIndex: 'batchNo' },
  { title: '审计日期', dataIndex: 'auditDate' },
  { title: '审计金额', slotName: 'auditAmount' },
  { title: '开票金额', slotName: 'invoiceAmount' },
  { title: '已支付金额', slotName: 'paidAmount' },
];
const attachmentColumns = [
  { title: '附件ID', dataIndex: 'attachmentId' },
  { title: '所属项目', slotName: 'projectId' },
  { title: '关联合同', slotName: 'contractId' },
  { title: '分类', dataIndex: 'category' },
  { title: '文件名', dataIndex: 'fileName' },
  { title: '上传时间', slotName: 'createdAt' },
];
const progressColumns = [
  { title: '进度ID', dataIndex: 'progressId' },
  { title: '阶段', dataIndex: 'stage' },
  { title: '完成度', slotName: 'percent' },
  { title: '记录日期', slotName: 'recordDate' },
  { title: '延期原因', dataIndex: 'delayReason' },
  { title: '现场问题', dataIndex: 'siteIssue' },
  { title: '整改记录', dataIndex: 'rectifyRecord' },
  { title: '备注', dataIndex: 'remark' },
  { title: '操作', slotName: 'action' },
];
const rules = {
  name: [{ required: true, message: '请输入项目名称' }],
  status: [{ required: true, message: '请选择工程状态' }],
};
const progressRules = {
  stage: [{ required: true, message: '请输入进度阶段' }],
};

const formatMoney = (value) => `¥${Number(value || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
const formatDate = (value) => (value ? String(value).replace('T', ' ').slice(0, 19) : '');
const detailProjectLabel = (projectId) => {
  const project = detailData.value.project;
  if (project && project.projectId === projectId) {
    return `${project.name}（${project.code || project.projectId}）`;
  }
  return projectId || '-';
};

const detailContractLabel = (contractId) => {
  const contracts = detailData.value.contracts || [];
  const item = contracts.find((row) => row.contractId === contractId);
  return item ? `${item.name}（${item.code || item.contractId}）` : contractId || '-';
};

const statusColor = (status) => PROJECT_STATUS_COLORS[status] || 'arcoblue';
const statusLabel = (status) => getDictLabel(statusOptions.value, status, status || '-');
const loadStatusOptions = async () => {
  const res = await getDictDataOptionselect({ dictType: PROJECT_STATUS_DICT_TYPE });
  if (res.code === 200) {
    statusOptions.value = normalizeDictOptions(res.data);
  }
};

const queryValue = (value) => (Array.isArray(value) ? value[0] || '' : value || '');

const applyRouteQuery = () => {
  queryForm.code = queryValue(route.query.code);
  queryForm.name = queryValue(route.query.name);
  queryForm.status = queryValue(route.query.status);
  queryForm.manager = queryValue(route.query.manager);
  pager.pageIndex = 1;
  currentPage.value = 1;
};

const loadTable = async () => {
  const res = await getProject({ ...pager, ...queryForm });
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
  queryForm.code = '';
  queryForm.name = '';
  queryForm.status = '';
  queryForm.manager = '';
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
    projectId: 0,
    code: nextAutoCode('GC'),
    name: '',
    category: '',
    status: '',
    partyA: '',
    partyB: '',
    supervisor: '',
    designer: '',
    address: '',
    manager: '',
    phone: '',
    budget: 0,
    startDate: '',
    endDate: '',
    recordNo: nextAutoCode('BA'),
    recordDate: '',
    remark: '',
  });
  projectAttachmentPath.value = '';
};

const handleAdd = () => {
  resetModalForm();
  modalVisible.value = true;
};

const handleUpdate = (record) => {
  Object.assign(modalForm, record);
  modalVisible.value = true;
};

const handleDelete = async (record) => {
  const res = await removeProject({ id: record.projectId });
  if (res.code === 200) {
    proxy.$notification.success('删除成功');
    await loadTable();
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleDetail = async (record) => {
  currentDetailProjectId.value = record.projectId;
  detailVisible.value = true;
  detailLoading.value = true;
  activeTab.value = 'contracts';
  try {
    const res = await getProjectSummary(record.projectId);
    if (res.code === 200) {
      detailData.value = res.data || {};
    } else {
      proxy.$notification.error(res.msg);
    }
  } finally {
    detailLoading.value = false;
  }
};

const handleCancel = () => {
  modalVisible.value = false;
};

/**
 * 上传立项资料前自动暂存工程（市面常见的「先传后存」体验）。
 */
const ensureProjectSaved = () =>
  new Promise((resolve, reject) => {
    if (modalForm.projectId) {
      resolve(modalForm.projectId);
      return;
    }
    proxy.$refs.modalFormRef.validate(async (errors) => {
      if (errors) {
        proxy.$message.warning('请先填写项目名称和工程状态后再上传');
        reject(new Error('validate'));
        return;
      }
      const res = await addProject(modalForm);
      if (res.code === 200) {
        modalForm.projectId = res.data;
        proxy.$notification.success('工程已自动暂存，可继续上传资料');
        await loadTable();
        resolve(res.data);
      } else {
        proxy.$notification.error(res.msg);
        reject(new Error(res.msg || 'save failed'));
      }
    });
  });

/**
 * 自动暂存完成后同步项目 ID。
 */
const handleProjectContextReady = (projectId) => {
  modalForm.projectId = projectId;
};

const resetProgressModalForm = () => {
  Object.assign(progressModalForm, {
    progressId: 0,
    projectId: currentDetailProjectId.value || 0,
    stage: '',
    percent: 0,
    recordDate: '',
    delayReason: '',
    siteIssue: '',
    rectifyRecord: '',
    remark: '',
  });
};

const handleAddProgress = () => {
  if (!currentDetailProjectId.value) {
    proxy.$message.error('请先打开工程详情');
    return;
  }
  resetProgressModalForm();
  progressModalVisible.value = true;
};

const handleUpdateProgress = (record) => {
  Object.assign(progressModalForm, record);
  progressModalVisible.value = true;
};

const handleDeleteProgress = async (record) => {
  const res = await removeProgress({ id: record.progressId });
  if (res.code === 200) {
    proxy.$notification.success('删除成功');
    await handleDetail({ projectId: currentDetailProjectId.value });
  } else {
    proxy.$notification.error(res.msg);
  }
};

const handleProgressCancel = () => {
  progressModalVisible.value = false;
};

const handleProgressSubmit = (done) => {
  proxy.$refs.progressFormRef.validate(async (errors) => {
    if (errors) {
      proxy.$message.error('表单校验失败');
      done(false);
      return;
    }
    const api = progressModalForm.progressId ? updateProgress : addProgress;
    const payload = { ...progressModalForm, projectId: currentDetailProjectId.value };
    const res = await api(payload);
    if (res.code === 200) {
      proxy.$notification.success(progressModalForm.progressId ? '修改成功' : '新增成功');
      progressModalVisible.value = false;
      await handleDetail({ projectId: currentDetailProjectId.value });
      done();
    } else {
      proxy.$notification.error(res.msg);
      done(false);
    }
  });
};

const handleSubmit = (done) => {
  proxy.$refs.modalFormRef.validate(async (errors) => {
    if (errors) {
      proxy.$message.error('表单校验失败');
      done(false);
      return;
    }
    const isNew = !modalForm.projectId;
    const api = modalForm.projectId ? updateProject : addProject;
    const res = await api(modalForm);
    if (res.code === 200) {
      if (isNew) {
        modalForm.projectId = res.data;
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
  const blob = await exportProjectExcel(queryForm);
  downloadBlob(blob, `工程项目清单_${new Date().toISOString().slice(0, 10)}.xlsx`);
};

watch(
  () => route.query,
  async () => {
    applyRouteQuery();
    await loadTable();
  }
);

onMounted(async () => {
  applyRouteQuery();
  await loadStatusOptions();
  await loadTable();
});
</script>

<style scoped lang="scss">
.detail-desc {
  margin-bottom: 16px;
}

.detail-tabs {
  margin-top: 8px;
}
</style>
