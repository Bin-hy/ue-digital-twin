<template>
  <div class="admin-container">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>用户管理</span>
          <el-button type="primary" @click="openCreateDialog">添加用户</el-button>
        </div>
      </template>
      
      <el-table :data="tableData" style="width: 100%" v-loading="loading">
        <el-table-column prop="user_id" label="ID" width="80" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="s_code" label="学号" />
        <el-table-column prop="gender" label="性别" />
        <el-table-column prop="age" label="年龄" />
        <el-table-column label="在线状态" width="100">
          <template #default="scope">
            <el-switch
              v-model="scope.row.is_online"
              @change="(val: any) => handleToggleOnline(scope.row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="primary" @click="handleSetLocation(scope.row)">设置位置</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="loadData"
        />
      </div>
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑用户' : '添加用户'"
      width="500px"
    >
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名" v-if="!isEdit">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码" v-if="!isEdit">
          <el-input v-model="form.password" type="password" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="学号">
          <el-input v-model="form.s_code" />
        </el-form-item>
        <el-form-item label="性别">
          <el-select v-model="form.gender">
            <el-option label="男" value="男" />
            <el-option label="女" value="女" />
            <el-option label="未知" value="未知" />
          </el-select>
        </el-form-item>
        <el-form-item label="年龄">
          <el-input-number v-model="form.age" :min="0" :max="120" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { fetchUsers, createUser, updateUser, deleteUser, updateUserStatus } from '../api';
import { ElMessage, ElMessageBox } from 'element-plus';

const router = useRouter();
const loading = ref(false);
const tableData = ref([]);
const total = ref(0);
const currentPage = ref(1);
const pageSize = ref(10);

const dialogVisible = ref(false);
const isEdit = ref(false);
const form = reactive({
  id: 0,
  username: '',
  password: '',
  nickname: '',
  s_code: '',
  gender: '未知',
  age: 0
});

const loadData = async () => {
  loading.value = true;
  try {
    const res = await fetchUsers(currentPage.value, pageSize.value);
    tableData.value = res.data;
    total.value = res.total;
  } catch (error) {
    ElMessage.error('加载失败');
  } finally {
    loading.value = false;
  }
};

const openCreateDialog = () => {
  isEdit.value = false;
  form.username = '';
  form.password = '';
  form.nickname = '';
  form.s_code = '';
  form.gender = '未知';
  form.age = 0;
  dialogVisible.value = true;
};

const handleEdit = (row: any) => {
  isEdit.value = true;
  form.id = row.user_id;
  form.nickname = row.nickname;
  form.s_code = row.s_code;
  form.gender = row.gender;
  form.age = row.age;
  dialogVisible.value = true;
};

const handleDelete = (row: any) => {
  ElMessageBox.confirm('确定删除该用户吗?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  }).then(async () => {
    try {
      await deleteUser(row.user_id);
      ElMessage.success('删除成功');
      loadData();
    } catch (error) {
      ElMessage.error('删除失败');
    }
  });
};

const handleToggleOnline = async (row: any, val: boolean) => {
  try {
    await updateUserStatus(row.user_id, val);
    ElMessage.success(`状态已更新为 ${val ? '在线' : '离线'}`);
  } catch (error) {
    row.is_online = !val; // Revert switch on error
    ElMessage.error('更新状态失败');
  }
};

const handleSetLocation = (row: any) => {
  router.push({
    name: 'Home',
    query: {
      action: 'pick_location',
      user_id: row.user_id,
      nickname: row.nickname
    }
  });
};

const submitForm = async () => {
  try {
    if (isEdit.value) {
      await updateUser(form.id, {
        nickname: form.nickname,
        s_code: form.s_code,
        gender: form.gender,
        age: form.age
      });
      ElMessage.success('更新成功');
    } else {
      await createUser({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        s_code: form.s_code,
        gender: form.gender,
        age: form.age
      });
      ElMessage.success('创建成功');
    }
    dialogVisible.value = false;
    loadData();
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败');
  }
};

onMounted(() => {
  loadData();
});
</script>

<style scoped>
.admin-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
