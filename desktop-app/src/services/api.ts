import axios from 'axios';

const API_BASE_URL = 'http://localhost:18060/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
});

export interface LoginStatus {
  is_logged_in: boolean;
  username?: string;
}

export interface PublishData {
  title: string;
  content: string;
  type: 'image' | 'video';
  images?: File[];
  video?: File;
  cover?: File;
}

export interface PublishResponse {
  title: string;
  content: string;
  images?: number;
  video?: string;
  cover?: string;
  type: string;
  status: string;
  post_id?: string;
}

export const checkLoginStatus = async (): Promise<{ data: LoginStatus }> => {
  const response = await api.get('/login/status');
  return response.data;
};

export const publishContent = async (data: PublishData): Promise<PublishResponse> => {
  console.log('发布数据:', data);
  
  const formData = new FormData();
  formData.append('title', data.title);
  formData.append('content', data.content);
  formData.append('type', data.type);
  
  if (data.type === 'image' && data.images) {
    console.log('添加图片文件:', data.images.length);
    data.images.forEach((image, index) => {
      console.log(`添加图片 ${index}:`, image.name);
      formData.append('images', image);
    });
  } else if (data.type === 'video' && data.video) {
    console.log('添加视频文件:', data.video.name);
    formData.append('video', data.video);
    if (data.cover) {
      console.log('添加封面文件:', data.cover.name);
      formData.append('cover', data.cover);
    }
  }
  
  console.log('发送 FormData 到后端...');
  try {
    const response = await api.post('/publish', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
    console.log('发布响应:', response.data);
    return response.data.data;
  } catch (error) {
    console.error('发布请求失败:', error);
    throw error;
  }
};

export const searchFeeds = async (keyword: string) => {
  const response = await api.get(`/feeds/search?keyword=${keyword}`);
  return response.data;
};

export const listFeeds = async () => {
  const response = await api.get('/feeds/list');
  return response.data;
};

export const performLogin = async (): Promise<{ data: LoginStatus }> => {
  const response = await api.post('/login');
  return response.data;
};