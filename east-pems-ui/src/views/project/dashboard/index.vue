<template>
  <div class="project-dashboard">
    <section class="overview-shell">
      <div class="overview-head">
        <div>
          <div class="eyebrow">工程台账</div>
          <h1>项目总览</h1>
          <p class="overview-desc">一眼掌握各阶段工程数量、合同支付进度与近期动态</p>
        </div>
        <a-space wrap>
          <a-button type="primary" @click="goProjectArchive()"><icon-apps /> 工程档案</a-button>
          <a-button @click="handleExportProject"><icon-download /> 导出项目</a-button>
          <a-button @click="handleExportPayment"><icon-download /> 导出支付</a-button>
        </a-space>
      </div>

      <div class="kpi-grid">
        <div
          v-for="item in kpiCards"
          :key="item.label"
          class="kpi-card"
          :style="{ '--kpi-accent': item.accent }"
        >
          <div class="kpi-top">
            <span class="kpi-label">{{ item.label }}</span>
            <span class="kpi-icon"><component :is="item.icon" /></span>
          </div>
          <div class="kpi-value">{{ item.value }}</div>
          <div class="kpi-sub">{{ item.sub }}</div>
        </div>
      </div>

      <div v-if="dashboardSummary.totalContract > 0" class="pay-progress">
        <div class="pay-progress-head">
          <span>合同支付进度</span>
          <strong>{{ payPercentText }}</strong>
        </div>
        <a-progress
          :percent="payPercent"
          :stroke-width="10"
          :show-text="false"
          color="#059669"
          track-color="#e2e8f0"
        />
        <div class="pay-progress-meta">
          <span>已付 {{ formatMoney(dashboardSummary.totalPaid) }}</span>
          <span>剩余 {{ formatMoney(dashboardSummary.totalRemain) }}</span>
          <span>合同总额 {{ formatMoney(dashboardSummary.totalContract) }}</span>
        </div>
      </div>
    </section>

    <section v-if="alertItems.length" class="alert-row" aria-label="重点关注">
      <button
        v-for="item in alertItems"
        :key="item.value"
        type="button"
        class="alert-chip"
        :style="{ '--alert-color': item.color }"
        @click="goProjectArchive({ status: item.value })"
      >
        <icon-exclamation-circle />
        <span>{{ item.label }} {{ item.count }} 项</span>
        <icon-right />
      </button>
    </section>

    <section class="status-grid" aria-label="项目状态筛选">
      <button
        v-for="item in statusCards"
        :key="item.value"
        class="status-card"
        type="button"
        :style="{ '--status-color': item.color, '--status-soft': item.soft }"
        @click="goProjectArchive({ status: item.value })"
      >
        <span class="status-dot"></span>
        <span class="status-main">
          <span class="status-name">{{ item.label }}</span>
          <strong>{{ item.count }}</strong>
          <span v-if="item.budget > 0" class="status-budget">预算 {{ formatMoney(item.budget) }}</span>
        </span>
        <icon-right class="status-arrow" />
      </button>
    </section>

    <div class="dashboard-grid">
      <a-card :bordered="false" class="panel-card project-panel">
        <a-form :model="queryForm" class="project-query-form" auto-label-width>
          <a-row :gutter="16" align="start" class="query-row">
            <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
              <a-form-item field="name" label="项目名称">
                <a-input v-model="queryForm.name" placeholder="请输入项目名称" allow-clear @press-enter="handleQuery" />
              </a-form-item>
            </a-col>
            <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8">
              <a-form-item field="status" label="工程状态">
                <a-select v-model="queryForm.status" placeholder="全部状态" allow-clear>
                  <a-option v-for="item in statusOptions" :key="item.value" :value="item.value">{{ item.label }}</a-option>
                </a-select>
              </a-form-item>
            </a-col>
            <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8" class="query-form-actions">
              <a-form-item hide-label>
                <a-space>
                  <a-button type="primary" @click="handleQuery"><icon-search /> 搜索</a-button>
                  <a-button @click="handleReset"><icon-loop /> 重置</a-button>
                </a-space>
              </a-form-item>
            </a-col>
          </a-row>
        </a-form>

        <div class="table-toolbar">
          <a-button type="text" @click="goProjectArchive(queryForm)"><icon-right /> 查看工程档案</a-button>
        </div>

        <a-table
          :columns="columns"
          :data="tableData"
          :pagination="{ 'show-total': true, 'show-jumper': true, 'show-page-size': true, total: pager.count, current: pager.pageIndex, pageSize: pager.pageSize }"
          row-key="projectId"
          @page-change="handlePageChange"
          @page-size-change="handlePageSizeChange"
        >
          <template #name="{ record }">
            <a-button type="text" class="project-link" @click="goProjectArchive(projectQuery(record))">
              {{ record.name || '-' }}
            </a-button>
          </template>
          <template #status="{ record }">
            <a-tag :color="statusColor(record.status)">{{ statusLabel(record.status) }}</a-tag>
          </template>
          <template #budget="{ record }">{{ formatMoney(record.budget) }}</template>
          <template #action="{ record }">
            <a-button type="text" @click="goProjectArchive(projectQuery(record))">打开 <icon-right /></a-button>
          </template>
        </a-table>
      </a-card>

      <div class="side-stack">
        <a-card :bordered="false" class="panel-card side-card">
          <template #title>
            <span class="side-title"><icon-calendar /> 质保到期提醒</span>
          </template>
          <template #extra>
            <a-tag v-if="dueWarrantyList.length" color="orangered" size="small">{{ dueWarrantyList.length }} 条</a-tag>
          </template>
          <a-empty v-if="!dueWarrantyList.length" description="暂无 30 天内到期合同" />
          <a-table v-else :columns="warrantyColumns" :data="dueWarrantyList" :pagination="false" size="small" row-key="contractId">
            <template #warrantyDate="{ record }">{{ formatDate(record.warrantyDate) }}</template>
            <template #remainAmount="{ record }">{{ formatMoney(record.remainAmount) }}</template>
          </a-table>
        </a-card>

        <a-card :bordered="false" class="panel-card side-card">
          <template #title>
            <span class="side-title"><icon-storage /> 最近支付记录</span>
          </template>
          <template #extra>
            <a-button type="text" size="mini" @click="router.push({ name: 'project-payment' })">全部 <icon-right /></a-button>
          </template>
          <a-empty v-if="!recentPayments.length" description="暂无支付记录" />
          <a-table v-else :columns="paymentColumns" :data="recentPayments" :pagination="false" size="small" row-key="paymentId">
            <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
            <template #contractId="{ record }">{{ contractLabel(record.contractId) }}</template>
            <template #amount="{ record }">{{ formatMoney(record.amount) }}</template>
            <template #payDate="{ record }">{{ formatDate(record.payDate) }}</template>
          </a-table>
        </a-card>

        <a-card :bordered="false" class="panel-card side-card">
          <template #title>
            <span class="side-title"><icon-file /> 最近审计记录</span>
          </template>
          <template #extra>
            <a-button type="text" size="mini" @click="router.push({ name: 'project-audit' })">全部 <icon-right /></a-button>
          </template>
          <a-empty v-if="!recentAudits.length" description="暂无审计记录" />
          <a-table v-else :columns="auditColumns" :data="recentAudits" :pagination="false" size="small" row-key="auditId">
            <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
            <template #auditAmount="{ record }">{{ formatMoney(record.auditAmount) }}</template>
            <template #auditDate="{ record }">{{ formatDate(record.auditDate) }}</template>
          </a-table>
        </a-card>

        <a-card :bordered="false" class="panel-card side-card">
          <template #title>
            <span class="side-title"><icon-schedule /> 最近进度记录</span>
          </template>
          <a-empty v-if="!recentProgress.length" description="暂无进度记录" />
          <a-table v-else :columns="progressColumns" :data="recentProgress" :pagination="false" size="small" row-key="progressId">
            <template #projectId="{ record }">{{ projectLabel(record.projectId) }}</template>
            <template #percent="{ record }">{{ formatPercent(record.percent) }}</template>
            <template #recordDate="{ record }">{{ formatDate(record.recordDate) }}</template>
          </a-table>
        </a-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { optionselect as getDictDataOptionselect } from '@/api/admin/sys-dict-data';
import { getContract } from '@/api/project/contract';
import { exportPaymentExcel, exportProjectExcel, getProject, getProjectDashboard } from '@/api/project/project';
import {
  PROJECT_STATUS_COLORS,
  PROJECT_STATUS_DICT_TYPE,
  PROJECT_STATUS_THEME,
} from '@/constants/project';
import { getDictLabel, normalizeDictOptions } from '@/utils/dict';

const { proxy } = getCurrentInstance();
const router = useRouter();

const statusOptions = ref([]);
const contractOptions = ref([]);
const projectOptions = ref([]);

const queryForm = reactive({ name: '', status: '' });
const pager = reactive({ count: 0, pageIndex: 1, pageSize: 8 });
const tableData = ref([]);
const statusCount = ref([]);
const dueWarrantyList = ref([]);
const recentPayments = ref([]);
const recentAudits = ref([]);
const recentProgress = ref([]);
const kpiCards = ref([]);
const dashboardSummary = reactive({
  totalBudget: 0,
  totalContract: 0,
  totalPaid: 0,
  totalRemain: 0,
  paymentCount: 0,
  auditCount: 0,
  paymentAttachmentCount: 0,
  auditAttachmentCount: 0,
});

const ALERT_STATUSES = [
  { value: '竣工验收', label: '待验收', color: '#7c3aed' },
  { value: '结算审计', label: '待结算', color: '#ca8a04' },
];

const columns = [
  { title: '项目名称', slotName: 'name', ellipsis: true, tooltip: true },
  { title: '项目编号', dataIndex: 'code', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'status', width: 120 },
  { title: '负责人', dataIndex: 'manager', width: 110 },
  { title: '总预算', slotName: 'budget', width: 150 },
  { title: '地址', dataIndex: 'address', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'action', width: 92 },
];
const warrantyColumns = [
  { title: '合同名称', dataIndex: 'name', ellipsis: true, tooltip: true },
  { title: '到期日', slotName: 'warrantyDate', width: 112 },
  { title: '剩余未付', slotName: 'remainAmount', width: 130 },
];
const paymentColumns = [
  { title: '所属项目', slotName: 'projectId', width: 180 },
  { title: '关联合同', slotName: 'contractId', width: 200 },
  { title: '支付日期', slotName: 'payDate', width: 112 },
  { title: '金额', slotName: 'amount', width: 130 },
];
const auditColumns = [
  { title: '所属项目', slotName: 'projectId', ellipsis: true, tooltip: true },
  { title: '审计日期', slotName: 'auditDate', width: 112 },
  { title: '审计金额', slotName: 'auditAmount', width: 130 },
];
const progressColumns = [
  { title: '所属项目', slotName: 'projectId', ellipsis: true, tooltip: true },
  { title: '阶段', dataIndex: 'stage', width: 100 },
  { title: '完成度', slotName: 'percent', width: 88 },
  { title: '记录日期', slotName: 'recordDate', width: 112 },
];

/**
 * 按状态汇总项目数量与预算，用于状态卡片展示。
 */
const statusCards = computed(() => {
  const countMap = statusCount.value.reduce((map, row) => {
    map[row.status] = { count: Number(row.count || 0), budget: Number(row.budget || 0) };
    return map;
  }, {});
  return statusOptions.value.map((item) => {
    const stat = countMap[item.value] || { count: 0, budget: 0 };
    return {
      ...item,
      count: stat.count,
      budget: stat.budget,
      ...((PROJECT_STATUS_THEME[item.value] || PROJECT_STATUS_THEME[item.label]) || { color: '#2563eb', soft: '#eff6ff' }),
    };
  });
});

/**
 * 待验收、待结算等重点状态提醒。
 */
const alertItems = computed(() => {
  const countMap = statusCount.value.reduce((map, row) => {
    map[row.status] = Number(row.count || 0);
    return map;
  }, {});
  return ALERT_STATUSES
    .map((item) => ({ ...item, count: countMap[item.value] || 0 }))
    .filter((item) => item.count > 0);
});

/**
 * 合同支付完成百分比（0-100）。
 */
const payPercent = computed(() => {
  const total = Number(dashboardSummary.totalContract || 0);
  if (total <= 0) return 0;
  return Math.min(100, Math.round((Number(dashboardSummary.totalPaid || 0) / total) * 1000) / 10);
});

const payPercentText = computed(() => `${payPercent.value}%`);

/**
 * 格式化金额为人民币展示。
 */
const formatMoney = (value) => `¥${Number(value || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

/**
 * 格式化日期为 yyyy-MM-dd。
 */
const formatDate = (value) => (value ? String(value).replace('T', ' ').slice(0, 10) : '-');

/**
 * 格式化进度百分比。
 */
const formatPercent = (value) => `${Number(value || 0).toFixed(0)}%`;

const statusColor = (status) => PROJECT_STATUS_COLORS[status] || 'arcoblue';
const statusLabel = (status) => getDictLabel(statusOptions.value, status, status || '-');

/**
 * 根据项目 ID 返回展示名称。
 */
const projectLabel = (projectId) => {
  const item = projectOptions.value.find((row) => row.projectId === projectId);
  return item ? `${item.name}（${item.code || item.projectId}）` : projectId || '-';
};

/**
 * 根据合同 ID 返回展示名称。
 */
const contractLabel = (contractId) => {
  const item = contractOptions.value.find((row) => row.contractId === contractId);
  return item ? `${item.name}（${item.code || item.contractId}）` : contractId || '-';
};

/**
 * 加载工程状态字典选项。
 */
const loadStatusOptions = async () => {
  const res = await getDictDataOptionselect({ dictType: PROJECT_STATUS_DICT_TYPE });
  if (res.code === 200) {
    statusOptions.value = normalizeDictOptions(res.data);
  }
};

/**
 * 加载项目下拉选项，供侧栏表格展示名称。
 */
const loadProjectOptions = async () => {
  const res = await getProject({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    projectOptions.value = res.data.list || [];
  }
};

/**
 * 加载合同下拉选项，供支付表格展示名称。
 */
const loadContracts = async () => {
  const res = await getContract({ pageIndex: 1, pageSize: 9999 });
  if (res.code === 200) {
    contractOptions.value = res.data.list || [];
  }
};

const cleanQuery = (query = {}) => Object.fromEntries(Object.entries(query).filter(([, value]) => value !== undefined && value !== null && value !== ''));
const projectQuery = (record) => cleanQuery({ code: record.code, name: record.code ? '' : record.name, status: record.status });
const goProjectArchive = (query = {}) => router.push({ name: 'project-archive', query: cleanQuery(query) });

/**
 * 加载看板汇总数据并刷新 KPI 卡片。
 */
const loadDashboard = async () => {
  const res = await getProjectDashboard();
  if (res.code !== 200) {
    proxy.$notification.error(res.msg);
    return;
  }
  const data = res.data || {};
  statusCount.value = data.statusCount || [];
  dueWarrantyList.value = data.dueWarrantyList || [];
  recentPayments.value = data.recentPayments || [];
  recentAudits.value = data.recentAudits || [];
  recentProgress.value = data.recentProgress || [];
  Object.assign(dashboardSummary, {
    totalBudget: data.totalBudget || 0,
    totalContract: data.totalContract || 0,
    totalPaid: data.totalPaid || 0,
    totalRemain: data.totalRemain || 0,
    paymentCount: data.paymentCount || 0,
    auditCount: data.auditCount || 0,
    paymentAttachmentCount: data.paymentAttachmentCount || 0,
    auditAttachmentCount: data.auditAttachmentCount || 0,
  });
  kpiCards.value = [
    { label: '项目数量', value: String(data.projectCount || 0), sub: '全部工程', accent: '#2563eb', icon: 'icon-apps' },
    { label: '总预算', value: formatMoney(data.totalBudget || 0), sub: '项目预算汇总', accent: '#0891b2', icon: 'icon-storage' },
    { label: '总合同额', value: formatMoney(data.totalContract || 0), sub: '合同台账', accent: '#7c3aed', icon: 'icon-file' },
    { label: '累计已付', value: formatMoney(data.totalPaid || 0), sub: '支付流水累计', accent: '#059669', icon: 'icon-check-circle' },
    { label: '剩余未付', value: formatMoney(data.totalRemain || 0), sub: '待核对金额', accent: '#d97706', icon: 'icon-exclamation-circle' },
    { label: '支付 / 审计', value: `${data.paymentCount || 0} / ${data.auditCount || 0}`, sub: `PDF 附件 ${data.paymentAttachmentCount || 0} / ${data.auditAttachmentCount || 0}`, accent: '#475569', icon: 'icon-schedule' },
  ];
};

/**
 * 分页加载工程项目列表。
 */
const loadProjects = async () => {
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
  await loadProjects();
};
const handleReset = async () => {
  queryForm.name = '';
  queryForm.status = '';
  pager.pageIndex = 1;
  await loadProjects();
};
const handlePageChange = async (page) => {
  pager.pageIndex = page;
  await loadProjects();
};
const handlePageSizeChange = async (pageSize) => {
  pager.pageSize = pageSize;
  pager.pageIndex = 1;
  await loadProjects();
};

/**
 * 触发浏览器下载 Blob 文件。
 */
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

const handleExportProject = async () => downloadBlob(await exportProjectExcel(queryForm), `工程项目清单_${new Date().toISOString().slice(0, 10)}.xlsx`);
const handleExportPayment = async () => downloadBlob(await exportPaymentExcel(queryForm), `支付流水_${new Date().toISOString().slice(0, 10)}.xlsx`);

onMounted(async () => {
  await loadStatusOptions();
  await Promise.all([loadProjectOptions(), loadContracts()]);
  await loadDashboard();
  await loadProjects();
});
</script>

<style lang="scss" scoped>
.project-dashboard { display: grid; gap: 16px; min-width: 0; color: #1f2937; }
.overview-shell, .kpi-card, .status-card, .panel-card { border: 1px solid #e5e7eb; border-radius: 10px; background: #fff; }
.overview-shell { padding: 20px 22px; background: linear-gradient(135deg, #f8fafc 0%, #eef2ff 100%); }
.overview-head { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 16px; align-items: start; min-width: 0; }
.overview-desc { margin: 8px 0 0; color: #64748b; font-size: 13px; line-height: 1.5; }
.eyebrow, .kpi-label, .kpi-sub, .status-name { color: #64748b; font-size: 12px; }
.eyebrow { font-size: 13px; font-weight: 600; letter-spacing: 0.02em; }
h1 { margin: 4px 0 0; color: #0f172a; font-size: 26px; line-height: 1.25; }
.kpi-grid, .status-grid { display: grid; gap: 12px; margin-top: 16px; }
.kpi-grid { grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); }
.kpi-card { padding: 14px 16px; border-top: 3px solid var(--kpi-accent); }
.kpi-top { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.kpi-icon { display: inline-flex; align-items: center; justify-content: center; width: 28px; height: 28px; border-radius: 8px; background: color-mix(in srgb, var(--kpi-accent) 12%, white); color: var(--kpi-accent); font-size: 15px; }
.kpi-value { margin: 8px 0 4px; color: #0f172a; font-size: 21px; font-weight: 700; line-height: 1.2; word-break: break-all; }
.pay-progress { margin-top: 16px; padding: 14px 16px; border: 1px solid #dbeafe; border-radius: 10px; background: #fff; }
.pay-progress-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; color: #334155; font-size: 13px; font-weight: 600; }
.pay-progress-head strong { color: #059669; font-size: 18px; }
.pay-progress-meta { display: flex; flex-wrap: wrap; gap: 12px 20px; margin-top: 10px; color: #64748b; font-size: 12px; }
.alert-row { display: flex; flex-wrap: wrap; gap: 10px; }
.alert-chip { display: inline-flex; align-items: center; gap: 6px; padding: 8px 14px; border: 1px solid color-mix(in srgb, var(--alert-color) 35%, white); border-radius: 999px; background: color-mix(in srgb, var(--alert-color) 8%, white); color: var(--alert-color); font-size: 13px; font-weight: 600; cursor: pointer; transition: box-shadow 0.2s ease, transform 0.2s ease; }
.alert-chip:hover { box-shadow: 0 6px 16px rgba(15, 23, 42, 0.08); transform: translateY(-1px); }
.status-grid { grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); margin-top: 0; }
.status-card { min-height: 72px; padding: 12px; display: grid; grid-template-columns: 10px minmax(0, 1fr) 18px; gap: 10px; align-items: center; cursor: pointer; text-align: left; transition: border-color 0.2s ease, box-shadow 0.2s ease, background 0.2s ease; }
.status-card:hover, .status-card:focus-visible { border-color: var(--status-color); background: var(--status-soft); box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08); outline: none; }
.status-dot { width: 10px; height: 38px; border-radius: 4px; background: var(--status-color); }
.status-main { display: grid; gap: 2px; }
.status-main strong { color: #0f172a; font-size: 24px; line-height: 1; }
.status-budget { color: #94a3b8; font-size: 11px; }
.status-arrow { color: var(--status-color); }
.dashboard-grid { display: grid; grid-template-columns: minmax(0, 1.4fr) minmax(320px, 420px); gap: 16px; align-items: start; min-width: 0; }
.project-panel { min-width: 0; }
.project-query-form {
  margin-bottom: 4px;
  :deep(.arco-form-item) { margin-bottom: 16px; }
  :deep(.arco-input-wrapper), :deep(.arco-select) { width: 100%; }
}
.table-toolbar { margin-bottom: 12px; }
.side-stack { display: grid; gap: 14px; min-width: 0; }
.side-title { display: inline-flex; align-items: center; gap: 6px; }
.project-link { padding-left: 0; font-weight: 600; }
@media (max-width: 1280px) { .dashboard-grid { grid-template-columns: 1fr; } }
@media (max-width: 1180px) { .overview-head { grid-template-columns: 1fr; } }
@media (max-width: 720px) { .overview-shell { padding: 16px; } .kpi-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .status-grid { grid-template-columns: 1fr; } .kpi-value { font-size: 18px; } }
</style>
