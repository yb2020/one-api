import React, { useEffect, useState } from 'react';
import {
  Button,
  Form,
  Grid,
  Header,
  Card,
  Statistic,
  Divider,
  Message,
  Segment,
  Radio,
  Label,
  Icon,
  Table,
  Tab,
} from 'semantic-ui-react';
import { API, showError, showInfo, showSuccess } from '../../helpers';
import { renderQuota } from '../../helpers/render';
import { useTranslation } from 'react-i18next';

const TopUp = () => {
  const { t } = useTranslation();
  const [redemptionCode, setRedemptionCode] = useState('');
  const [topUpLink, setTopUpLink] = useState('');
  const [userQuota, setUserQuota] = useState(0);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [user, setUser] = useState({});

  // Online payment states
  const [paymentMethods, setPaymentMethods] = useState([]);
  const [selectedMethod, setSelectedMethod] = useState('');
  const [amount, setAmount] = useState(10);
  const [isPaying, setIsPaying] = useState(false);
  const [orders, setOrders] = useState([]);
  const [activeTab, setActiveTab] = useState(0);

  const presetAmounts = [5, 10, 20, 50, 100, 200];

  const topUp = async () => {
    if (redemptionCode === '') {
      showInfo(t('topup.redeem_code.empty_code'));
      return;
    }
    setIsSubmitting(true);
    try {
      const res = await API.post('/api/user/topup', {
        key: redemptionCode,
      });
      const { success, message, data } = res.data;
      if (success) {
        showSuccess(t('topup.redeem_code.success'));
        setUserQuota((quota) => {
          return quota + data;
        });
        setRedemptionCode('');
      } else {
        showError(message);
      }
    } catch (err) {
      showError(t('topup.redeem_code.request_failed'));
    } finally {
      setIsSubmitting(false);
    }
  };

  const openTopUpLink = () => {
    if (!topUpLink) {
      showError(t('topup.redeem_code.no_link'));
      return;
    }
    let url = new URL(topUpLink);
    let username = user.username;
    let user_id = user.id;
    url.searchParams.append('username', username);
    url.searchParams.append('user_id', user_id);
    url.searchParams.append('transaction_id', crypto.randomUUID());
    window.open(url.toString(), '_blank');
  };

  const getUserQuota = async () => {
    let res = await API.get(`/api/user/self`);
    const { success, message, data } = res.data;
    if (success) {
      setUserQuota(data.quota);
      setUser(data);
    } else {
      showError(message);
    }
  };

  const getPaymentMethods = async () => {
    try {
      const res = await API.get('/api/payment/methods');
      const { success, data } = res.data;
      if (success && data) {
        setPaymentMethods(data);
        if (data.length > 0) {
          setSelectedMethod(data[0].name);
        }
      }
    } catch (err) {
      console.error('Failed to get payment methods:', err);
    }
  };

  const getOrders = async () => {
    try {
      const res = await API.get('/api/order/?p=0&size=10');
      const { success, data } = res.data;
      if (success && data) {
        setOrders(data);
      }
    } catch (err) {
      console.error('Failed to get orders:', err);
    }
  };

  const createPayment = async () => {
    if (!selectedMethod) {
      showError('请选择支付方式');
      return;
    }
    if (amount < 1) {
      showError('充值金额不能小于 $1');
      return;
    }
    setIsPaying(true);
    try {
      const res = await API.post('/api/order/create', {
        amount: amount,
        payment_method: selectedMethod,
      });
      const { success, message, data } = res.data;
      if (success && data && data.payment_url) {
        showSuccess('订单创建成功，正在跳转到支付页面...');
        window.open(data.payment_url, '_blank');
        // Refresh orders
        setTimeout(() => getOrders(), 1000);
      } else {
        showError(message || '创建订单失败');
      }
    } catch (err) {
      showError('创建订单失败: ' + (err.message || '未知错误'));
    } finally {
      setIsPaying(false);
    }
  };

  const getStatusText = (status) => {
    const statusMap = {
      1: { text: '待支付', color: 'orange' },
      2: { text: '已支付', color: 'green' },
      3: { text: '已取消', color: 'grey' },
      4: { text: '已退款', color: 'red' },
    };
    return statusMap[status] || { text: '未知', color: 'black' };
  };

  const getMethodName = (method) => {
    const methodNames = {
      stripe: 'Stripe',
      paypal: 'PayPal',
      worldfirst: 'World First',
    };
    return methodNames[method] || method;
  };

  useEffect(() => {
    let status = localStorage.getItem('status');
    if (status) {
      status = JSON.parse(status);
      if (status.top_up_link) {
        setTopUpLink(status.top_up_link);
      }
    }
    getUserQuota().then();
    getPaymentMethods().then();
    getOrders().then();
  }, []);

  // Check for payment return
  useEffect(() => {
    const urlParams = new URLSearchParams(window.location.search);
    const success = urlParams.get('success');
    const tradeNo = urlParams.get('trade_no');

    if (success === 'true' && tradeNo) {
      showSuccess('支付成功！请稍后刷新查看余额');
      // Clean URL
      window.history.replaceState({}, document.title, window.location.pathname);
      // Refresh data
      setTimeout(() => {
        getUserQuota();
        getOrders();
      }, 2000);
    } else if (urlParams.get('cancelled') === 'true') {
      showInfo('支付已取消');
      window.history.replaceState({}, document.title, window.location.pathname);
    }
  }, []);

  const renderOnlinePayment = () => (
    <Card fluid style={{ boxShadow: '0 1px 3px rgba(0,0,0,0.1)' }}>
      <Card.Content>
        <Card.Header>
          <Header as='h3' style={{ color: '#2185d0', margin: '1em' }}>
            <Icon name='credit card outline' />
            在线充值
          </Header>
        </Card.Header>
        <Card.Description style={{ padding: '1em' }}>
          {/* Amount Selection */}
          <Form>
            <Form.Field>
              <label>选择充值金额 (USD)</label>
            </Form.Field>
            <Form.Field>
              <Button.Group widths={6}>
                {presetAmounts.map((amt) => (
                  <Button
                    key={amt}
                    toggle
                    active={amount === amt}
                    onClick={() => setAmount(amt)}
                    primary={amount === amt}
                  >
                    ${amt}
                  </Button>
                ))}
              </Button.Group>
            </Form.Field>
            <Form.Field>
              <label>或输入自定义金额</label>
              <Form.Input
                type='number'
                min='1'
                step='1'
                value={amount}
                onChange={(e) => setAmount(parseFloat(e.target.value) || 0)}
                labelPosition='left'
              >
                <Label basic>$</Label>
                <input />
                <Label>.00</Label>
              </Form.Input>
            </Form.Field>

            <Divider />

            {/* Payment Method Selection */}
            <Form.Field>
              <label>选择支付方式</label>
            </Form.Field>
            {paymentMethods.length === 0 ? (
              <Message warning>
                <Message.Header>暂无可用支付方式</Message.Header>
                <p>请联系管理员配置支付渠道</p>
              </Message>
            ) : (
              <Form.Field>
                {paymentMethods.map((method) => (
                  <Radio
                    key={method.name}
                    label={method.display_name}
                    name='paymentMethod'
                    value={method.name}
                    checked={selectedMethod === method.name}
                    onChange={(e, { value }) => setSelectedMethod(value)}
                    style={{ marginRight: '1.5em' }}
                  />
                ))}
              </Form.Field>
            )}

            <Divider />

            {/* Summary */}
            <Segment secondary>
              <Grid columns={2}>
                <Grid.Column>
                  <strong>充值金额:</strong>
                </Grid.Column>
                <Grid.Column textAlign='right'>
                  <strong>${amount.toFixed(2)}</strong>
                </Grid.Column>
                <Grid.Column>
                  <strong>预计获得额度:</strong>
                </Grid.Column>
                <Grid.Column textAlign='right'>
                  <strong>{renderQuota(amount * 500000, t)}</strong>
                </Grid.Column>
              </Grid>
            </Segment>

            <Button
              primary
              fluid
              size='large'
              onClick={createPayment}
              loading={isPaying}
              disabled={isPaying || paymentMethods.length === 0}
              style={{ marginTop: '1em' }}
            >
              <Icon name='payment' />
              立即支付 ${amount.toFixed(2)}
            </Button>
          </Form>
        </Card.Description>
      </Card.Content>
    </Card>
  );

  const renderOrderHistory = () => (
    <Card fluid style={{ boxShadow: '0 1px 3px rgba(0,0,0,0.1)' }}>
      <Card.Content>
        <Card.Header>
          <Header as='h3' style={{ color: '#2185d0', margin: '1em' }}>
            <Icon name='history' />
            充值记录
          </Header>
        </Card.Header>
        <Card.Description style={{ padding: '1em' }}>
          {orders.length === 0 ? (
            <Message info>
              <Message.Header>暂无充值记录</Message.Header>
              <p>您的充值记录将显示在这里</p>
            </Message>
          ) : (
            <Table celled striped>
              <Table.Header>
                <Table.Row>
                  <Table.HeaderCell>订单号</Table.HeaderCell>
                  <Table.HeaderCell>金额</Table.HeaderCell>
                  <Table.HeaderCell>支付方式</Table.HeaderCell>
                  <Table.HeaderCell>状态</Table.HeaderCell>
                  <Table.HeaderCell>时间</Table.HeaderCell>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {orders.map((order) => {
                  const statusInfo = getStatusText(order.status);
                  return (
                    <Table.Row key={order.id}>
                      <Table.Cell collapsing>{order.trade_no}</Table.Cell>
                      <Table.Cell>${order.amount.toFixed(2)}</Table.Cell>
                      <Table.Cell>{getMethodName(order.payment_method)}</Table.Cell>
                      <Table.Cell>
                        <Label color={statusInfo.color} size='small'>
                          {statusInfo.text}
                        </Label>
                      </Table.Cell>
                      <Table.Cell>
                        {new Date(order.created_time * 1000).toLocaleString()}
                      </Table.Cell>
                    </Table.Row>
                  );
                })}
              </Table.Body>
            </Table>
          )}
        </Card.Description>
      </Card.Content>
    </Card>
  );

  const panes = [
    {
      menuItem: '在线充值',
      render: () => <Tab.Pane>{renderOnlinePayment()}</Tab.Pane>,
    },
    {
      menuItem: '充值记录',
      render: () => <Tab.Pane>{renderOrderHistory()}</Tab.Pane>,
    },
    {
      menuItem: '兑换码充值',
      render: () => (
        <Tab.Pane>
          <Card fluid style={{ boxShadow: '0 1px 3px rgba(0,0,0,0.1)' }}>
            <Card.Content>
              <Card.Header>
                <Header as='h3' style={{ color: '#21ba45', margin: '1em' }}>
                  <Icon name='ticket alternate' />
                  {t('topup.redeem_code.title')}
                </Header>
              </Card.Header>
              <Card.Description style={{ padding: '1em' }}>
                <Form.Input
                  fluid
                  icon='key'
                  iconPosition='left'
                  placeholder={t('topup.redeem_code.placeholder')}
                  value={redemptionCode}
                  onChange={(e) => {
                    setRedemptionCode(e.target.value);
                  }}
                  onPaste={(e) => {
                    e.preventDefault();
                    const pastedText = e.clipboardData.getData('text');
                    setRedemptionCode(pastedText.trim());
                  }}
                  action={
                    <Button
                      icon='paste'
                      content={t('topup.redeem_code.paste')}
                      onClick={async () => {
                        try {
                          const text = await navigator.clipboard.readText();
                          setRedemptionCode(text.trim());
                        } catch (err) {
                          showError(t('topup.redeem_code.paste_error'));
                        }
                      }}
                    />
                  }
                />
                <Button
                  color='green'
                  fluid
                  size='large'
                  onClick={topUp}
                  loading={isSubmitting}
                  disabled={isSubmitting}
                  style={{ marginTop: '1em' }}
                >
                  {isSubmitting
                    ? t('topup.redeem_code.submitting')
                    : t('topup.redeem_code.submit')}
                </Button>
              </Card.Description>
            </Card.Content>
          </Card>
        </Tab.Pane>
      ),
    },
  ];

  return (
    <div className='dashboard-container'>
      <Card fluid className='chart-card'>
        <Card.Content>
          <Card.Header>
            <Header as='h2'>{t('topup.title')}</Header>
          </Card.Header>

          {/* Current Quota Display */}
          <Segment secondary style={{ marginBottom: '1.5em' }}>
            <Statistic>
              <Statistic.Value style={{ color: '#2185d0' }}>
                {renderQuota(userQuota, t)}
              </Statistic.Value>
              <Statistic.Label>{t('topup.get_code.current_quota')}</Statistic.Label>
            </Statistic>
          </Segment>

          {/* Payment Tabs */}
          <Tab
            panes={panes}
            activeIndex={activeTab}
            onTabChange={(e, { activeIndex }) => setActiveTab(activeIndex)}
          />

          {/* External TopUp Link (if configured) */}
          {topUpLink && (
            <>
              <Divider section />
              <Message info>
                <Message.Header>其他充值方式</Message.Header>
                <p>您也可以通过以下链接进行充值</p>
                <Button primary onClick={openTopUpLink}>
                  <Icon name='external alternate' />
                  前往充值页面
                </Button>
              </Message>
            </>
          )}
        </Card.Content>
      </Card>
    </div>
  );
};

export default TopUp;
