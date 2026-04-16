import React, { useState } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import { Button, Card, Header, Icon, Message, Segment, Statistic } from 'semantic-ui-react';
import { API, showError, showSuccess } from '../../helpers';

const MockPayment = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [completed, setCompleted] = useState(false);

  const tradeNo = searchParams.get('trade_no') || '';
  const amount = searchParams.get('amount') || '0.00';
  const method = searchParams.get('method') || 'stripe';

  const methodNames = {
    stripe: 'Stripe',
    paypal: 'PayPal',
    worldfirst: 'World First',
  };

  const methodIcons = {
    stripe: 'credit card outline',
    paypal: 'paypal',
    worldfirst: 'dollar',
  };

  const methodColors = {
    stripe: 'blue',
    paypal: 'blue',
    worldfirst: 'green',
  };

  const handlePayment = async () => {
    setLoading(true);
    try {
      const res = await API.post('/api/payment/mock/complete', {
        trade_no: tradeNo,
      });
      const { success, message } = res.data;
      if (success) {
        showSuccess('Payment successful!');
        setCompleted(true);
        setTimeout(() => {
          navigate('/topup');
        }, 2000);
      } else {
        showError(message || 'Payment failed');
      }
    } catch (err) {
      showError('Payment failed: ' + (err.message || 'Unknown error'));
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = () => {
    navigate('/topup?cancelled=true');
  };

  if (!tradeNo) {
    return (
      <div style={{ padding: '2em', maxWidth: '600px', margin: '0 auto' }}>
        <Message negative>
          <Message.Header>Invalid Payment Link</Message.Header>
          <p>The payment link is invalid or has expired.</p>
        </Message>
        <Button primary onClick={() => navigate('/topup')}>
          Back to Top Up
        </Button>
      </div>
    );
  }

  if (completed) {
    return (
      <div style={{ padding: '2em', maxWidth: '600px', margin: '0 auto' }}>
        <Card fluid>
          <Card.Content textAlign='center'>
            <Icon name='check circle' size='huge' color='green' style={{ marginBottom: '1em' }} />
            <Header as='h2' color='green'>Payment Successful!</Header>
            <p>Your account has been credited.</p>
            <p>Redirecting to top up page...</p>
          </Card.Content>
        </Card>
      </div>
    );
  }

  return (
    <div style={{ padding: '2em', maxWidth: '600px', margin: '0 auto' }}>
      <Card fluid>
        <Card.Content>
          <Card.Header>
            <Header as='h2' textAlign='center'>
              <Icon name={methodIcons[method] || 'payment'} color={methodColors[method]} />
              Test Payment - {methodNames[method] || method}
            </Header>
          </Card.Header>
        </Card.Content>
        <Card.Content>
          <Message info>
            <Message.Header>Test Mode</Message.Header>
            <p>This is a simulated payment for testing purposes. No real charge will be made.</p>
          </Message>

          <Segment>
            <Header as='h4'>Order Details</Header>
            <div style={{ marginBottom: '0.5em' }}>
              <strong>Order Number:</strong> {tradeNo}
            </div>
            <div style={{ marginBottom: '0.5em' }}>
              <strong>Payment Method:</strong> {methodNames[method] || method}
            </div>
          </Segment>

          <Segment secondary textAlign='center'>
            <Statistic>
              <Statistic.Label>Amount to Pay</Statistic.Label>
              <Statistic.Value>${parseFloat(amount).toFixed(2)}</Statistic.Value>
            </Statistic>
          </Segment>

          {method === 'stripe' && (
            <Segment>
              <Header as='h4'>Test Card Information</Header>
              <p><strong>Card Number:</strong> 4242 4242 4242 4242</p>
              <p><strong>Expiry:</strong> Any future date (e.g., 12/25)</p>
              <p><strong>CVC:</strong> Any 3 digits (e.g., 123)</p>
            </Segment>
          )}

          {method === 'paypal' && (
            <Segment>
              <Header as='h4'>PayPal Sandbox Test</Header>
              <p>Use PayPal sandbox test account to complete payment.</p>
              <p>Create test accounts at: <a href="https://developer.paypal.com/developer/accounts/" target="_blank" rel="noopener noreferrer">PayPal Developer</a></p>
            </Segment>
          )}

          {method === 'worldfirst' && (
            <Segment>
              <Header as='h4'>World First Test</Header>
              <p>World First uses manual confirmation or custom integration.</p>
              <p>Click "Simulate Payment" to complete the order.</p>
            </Segment>
          )}

          <Button.Group fluid style={{ marginTop: '1em' }}>
            <Button negative onClick={handleCancel} disabled={loading}>
              <Icon name='cancel' />
              Cancel
            </Button>
            <Button.Or />
            <Button positive onClick={handlePayment} loading={loading} disabled={loading}>
              <Icon name='check' />
              Simulate Payment
            </Button>
          </Button.Group>
        </Card.Content>
      </Card>
    </div>
  );
};

export default MockPayment;
