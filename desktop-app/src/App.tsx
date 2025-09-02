import React, { useState } from 'react';
import { Layout, Menu, Card, Button, Form, Input, Upload, Select, Space, Spin, message, List, Typography } from 'antd';
import { InboxOutlined, CheckCircleOutlined, CloseCircleOutlined, ClearOutlined } from '@ant-design/icons';
import { useQuery, useMutation } from 'react-query';
import { publishContent, checkLoginStatus, performLogin } from './services/api';
import './App.css';

const { Header, Content, Sider } = Layout;
const { TextArea } = Input;
const { Option } = Select;
const { Text } = Typography;

function App() {
  const [selectedPlatforms, setSelectedPlatforms] = useState<string[]>(['xiaohongshu']);
  const [form] = Form.useForm();
  const [logs, setLogs] = useState<string[]>([]);

  const addLog = (message: string) => {
    const timestamp = new Date().toLocaleTimeString();
    setLogs(prev => [...prev, `[${timestamp}] ${message}`]);
  };

  const clearLogs = () => {
    setLogs([]);
  };

  // 查询登录状态
  const { data: loginStatus, refetch: refetchStatus } = useQuery(
    'loginStatus',
    checkLoginStatus,
    { refetchInterval: 30000 }
  );

  // 发布内容 mutation
  const publishMutation = useMutation(publishContent, {
    onMutate: () => {
      addLog('开始发布内容...');
    },
    onSuccess: (data) => {
      addLog('内容发布成功！');
      addLog(`发布结果: ${JSON.stringify(data, null, 2)}`);
      message.success('内容发布成功！');
      form.resetFields();
    },
    onError: (error: any) => {
      addLog(`发布失败: ${error.message}`);
      console.error('发布错误详情:', error);
      message.error(`发布失败: ${error.message}`);
    }
  });

  // 登录 mutation
  const loginMutation = useMutation(performLogin, {
    onMutate: () => {
      addLog('开始登录流程...');
    },
    onSuccess: () => {
      addLog('登录成功！');
      message.success('登录成功！');
      refetchStatus(); // 刷新登录状态
    },
    onError: (error: any) => {
      addLog(`登录失败: ${error.message}`);
      message.error(`登录失败: ${error.message}`);
    }
  });

  const handleSubmit = (values: any) => {
    addLog(`准备发布: ${values.title}`);
    addLog(`内容类型: ${values.type}`);
    
    console.log('表单数据:', values);
    console.log('文件数据:', values.files);
    
    if (values.type === 'image') {
      const imageCount = values.files?.fileList?.length || values.files?.length || 0;
      addLog(`图片数量: ${imageCount}`);
    } else if (values.type === 'video') {
      const fileName = values.files?.fileList?.[0]?.name || values.files?.[0]?.name || '未选择';
      addLog(`视频文件: ${fileName}`);
    }
    
    // 修复文件对象获取逻辑
    let images, video, cover;
    
    if (values.type === 'image' && values.files) {
      if (values.files.fileList) {
        // Ant Design Upload 组件的文件格式
        images = values.files.fileList.map((f: any) => f.originFileObj || f);
      } else if (Array.isArray(values.files)) {
        images = values.files.map((f: any) => f.originFileObj || f);
      }
      addLog(`实际处理图片数量: ${images?.length || 0}`);
    } else if (values.type === 'video' && values.files) {
      if (values.files.fileList) {
        video = values.files.fileList[0]?.originFileObj || values.files.fileList[0];
      } else if (Array.isArray(values.files)) {
        video = values.files[0]?.originFileObj || values.files[0];
      }
      addLog(`实际处理视频文件: ${video?.name || '无'}`);
    }
    
    const publishData = {
      title: values.title,
      content: values.content,
      type: values.type,
      images,
      video,
      cover
    };
    
    console.log('发布数据:', publishData);
    addLog('开始调用发布接口...');
    publishMutation.mutate(publishData);
  };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ background: '#fff', padding: '0 24px', borderBottom: '1px solid #f0f0f0' }}>
        <div style={{ fontSize: '18px', fontWeight: 'bold', color: '#1890ff' }}>
          🚀 跨平台内容分发工具
        </div>
      </Header>
      
      <Layout>
        <Sider width={280} style={{ background: '#fff', borderRight: '1px solid #f0f0f0' }}>
          <div style={{ padding: '16px' }}>
            <Card title="平台状态" size="small">
              <Space direction="vertical" style={{ width: '100%' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>📱 小红书</span>
                  {loginStatus?.data?.is_logged_in ? 
                    <CheckCircleOutlined style={{ color: '#52c41a' }} /> : 
                    <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                  }
                </div>
                {!loginStatus?.data?.is_logged_in && (
                  <Button 
                    type="primary" 
                    size="small" 
                    loading={loginMutation.isLoading}
                    onClick={() => loginMutation.mutate()}
                    style={{ width: '100%', marginTop: '8px' }}
                  >
                    {loginMutation.isLoading ? '登录中...' : '🔑 小红书登录'}
                  </Button>
                )}
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>📱 微博</span>
                  <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span>📱 抖音</span>
                  <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                </div>
              </Space>
              <Button 
                type="link" 
                size="small" 
                onClick={() => refetchStatus()}
                style={{ padding: '4px 0', marginTop: '8px' }}
              >
                刷新状态
              </Button>
            </Card>
          </div>
        </Sider>
        
        <Content style={{ padding: '24px', background: '#f5f5f5' }}>
          <div style={{ maxWidth: '1200px', margin: '0 auto' }}>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 400px', gap: '24px' }}>
              <Card title="📝 创建内容">
                <Form form={form} onFinish={handleSubmit} layout="vertical">
                  <Form.Item 
                    name="title" 
                    label="标题" 
                    rules={[{ required: true, message: '请输入标题' }]}
                  >
                    <Input placeholder="输入内容标题" />
                  </Form.Item>

                  <Form.Item 
                    name="content" 
                    label="内容" 
                    rules={[{ required: true, message: '请输入内容' }]}
                  >
                    <TextArea rows={4} placeholder="输入内容描述..." />
                  </Form.Item>

                  <Form.Item 
                    name="type" 
                    label="内容类型" 
                    rules={[{ required: true, message: '请选择内容类型' }]}
                  >
                    <Select placeholder="选择内容类型">
                      <Option value="image">📸 图文</Option>
                      <Option value="video">🎬 视频</Option>
                    </Select>
                  </Form.Item>

                  <Form.Item 
                    name="files" 
                    label="媒体文件"
                    rules={[{ required: true, message: '请上传媒体文件' }]}
                  >
                    <Upload.Dragger 
                      multiple 
                      beforeUpload={() => false}
                      accept="image/*,video/*"
                    >
                      <p className="ant-upload-drag-icon">
                        <InboxOutlined />
                      </p>
                      <p className="ant-upload-text">点击或拖拽文件到此区域上传</p>
                      <p className="ant-upload-hint">支持图片和视频文件</p>
                    </Upload.Dragger>
                  </Form.Item>

                  <Form.Item>
                    <Space>
                      <Button 
                        type="primary" 
                        htmlType="submit" 
                        loading={publishMutation.isLoading}
                        disabled={!loginStatus?.data?.is_logged_in}
                      >
                        {publishMutation.isLoading ? '发布中...' : '🚀 立即发布'}
                      </Button>
                      <Button htmlType="reset">重置</Button>
                    </Space>
                  </Form.Item>
                </Form>
              </Card>

              <Card 
                title="📋 操作日志" 
                extra={
                  <Button 
                    size="small" 
                    icon={<ClearOutlined />} 
                    onClick={clearLogs}
                  >
                    清空
                  </Button>
                }
              >
                <div style={{ height: '500px', overflow: 'auto' }}>
                  <List
                    size="small"
                    dataSource={logs}
                    renderItem={(item, index) => (
                      <List.Item key={index}>
                        <Text code style={{ fontSize: '12px', whiteSpace: 'pre-wrap' }}>
                          {item}
                        </Text>
                      </List.Item>
                    )}
                    locale={{ emptyText: '暂无日志' }}
                  />
                </div>
              </Card>
            </div>
          </div>
        </Content>
      </Layout>
    </Layout>
  );
}

export default App;