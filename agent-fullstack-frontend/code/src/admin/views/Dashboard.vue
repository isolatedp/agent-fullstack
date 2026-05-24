<template>
  <div class="dashboard-container p-4">
    <h2>Admin Dashboard</h2>
    <div class="row mt-4">
      <div class="col-md-3">
        <div class="card bg-primary text-white mb-4">
          <div class="card-body">
            <h5>Total Users</h5>
            <h3>1,234</h3>
          </div>
        </div>
      </div>
      <div class="col-md-3">
        <div class="card bg-success text-white mb-4">
          <div class="card-body">
            <h5>Active Sessions</h5>
            <h3>456</h3>
          </div>
        </div>
      </div>
      <div class="col-md-3">
        <div class="card bg-warning text-dark mb-4">
          <div class="card-body">
            <h5>System Alerts</h5>
            <h3>12</h3>
          </div>
        </div>
      </div>
      <div class="col-md-3">
        <div class="card bg-info text-white mb-4">
          <div class="card-body">
            <h5>Resource Usage</h5>
            <h3>78%</h3>
          </div>
        </div>
      </div>
    </div>
    <div class="mt-4">
      <h4>Quick Actions</h4>
      <button class="btn btn-outline-primary me-2">Manage Users</button>
      <button class="btn btn-outline-primary me-2">View Logs</button>
      <button class="btn btn-outline-primary">System Config</button>
    </div>
  </div>
</template>

<script setup lang="ts">
</script>

<style scoped>
.dashboard-container {
  min-height: 100vh;
}
</style>
