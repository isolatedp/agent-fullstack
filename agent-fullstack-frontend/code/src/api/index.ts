import axios, { AxiosInstance, AxiosResponse, InternalAxiosRequestConfig } from 'axios';

export interface ApiResponse<T = any> {
  status: number; // 1: Success, 2: Warning, 0: Failed, -5: Unauthorized, -9: System Error
  message: string;
  data: T;
}

const apiClient: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 10000,
});

apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('auth_token');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

apiClient.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const apiResponse = response.data;
    
    switch (apiResponse.status) {
      case 1: // Success
      case 2: // Warning
        return apiResponse;
      case 0: // Failed
        return Promise.reject(new Error(apiResponse.message || 'Operation failed'));
      case -5: // Unauthorized
        localStorage.removeItem('auth_token');
        localStorage.removeItem('user_role');
        window.location.href = '/login.html';
        return Promise.reject(new Error('Unauthorized access'));
      case -9: // System Error
        return Promise.reject(new Error('Internal system error'));
      default:
        return Promise.reject(new Error('Unknown error occurred'));
    }
  },
  (error) => {
    const msg = error.response?.data?.message;
    return Promise.reject(new Error(msg || error.message));
  }
);

export default apiClient;
