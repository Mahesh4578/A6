// Test script to reproduce CORS error
const axios = require('axios');

async function testCORS() {
    console.log('Testing CORS for /register endpoint...');
    
    try {
        const response = await axios.post('http://localhost:8080/register', {
            email: "test@example.com",
            password: "testpassword"
        }, {
            headers: {
                'Content-Type': 'application/json',
                'Origin': 'http://localhost:3000'
            }
        });
        
        console.log('Success:', response.data);
        console.log('Response headers:', response.headers);
    } catch (error) {
        console.error('Error details:');
        console.error('Status:', error.response?.status);
        console.error('Headers:', error.response?.headers);
        console.error('Data:', error.response?.data);
        console.error('Message:', error.message);
    }
}

// Test preflight request
async function testPreflight() {
    console.log('\nTesting CORS preflight (OPTIONS request)...');
    
    try {
        const response = await axios.request({
            method: 'OPTIONS',
            url: 'http://localhost:8080/register',
            headers: {
                'Origin': 'http://localhost:3000',
                'Access-Control-Request-Method': 'POST',
                'Access-Control-Request-Headers': 'Content-Type'
            }
        });
        
        console.log('Preflight Success!');
        console.log('Status:', response.status);
        console.log('CORS Headers:', {
            'Access-Control-Allow-Origin': response.headers['access-control-allow-origin'],
            'Access-Control-Allow-Methods': response.headers['access-control-allow-methods'],
            'Access-Control-Allow-Headers': response.headers['access-control-allow-headers'],
            'Access-Control-Allow-Credentials': response.headers['access-control-allow-credentials']
        });
    } catch (error) {
        console.error('Preflight Error:');
        console.error('Status:', error.response?.status);
        console.error('Message:', error.message);
    }
}

testPreflight().then(() => testCORS());