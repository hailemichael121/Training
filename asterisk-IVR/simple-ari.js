const AriClient = require('ari-client');

console.log('🔄 Connecting to Asterisk ARI...');

AriClient.connect('http://localhost:8089', 'admin', 'asterisk123')
  .then(ari => {
    console.log('✅ Connected to ARI!');
    
    // Handle calls entering Stasis
    ari.on('StasisStart', async (event, channel) => {
      console.log(`\n📞 Call received!`);
      console.log(`   From: ${channel.caller.number || 'Unknown'}`);
      console.log(`   To: ${channel.dialplan.exten}`);
      console.log(`   Channel: ${channel.id}`);
      
      try {
        // Answer the call
        await ari.channels.answer({ channelId: channel.id });
        console.log('✅ Call answered');
        
        // Play hello world
        await ari.channels.play({
          channelId: channel.id,
          media: 'sound:hello-world'
        });
        
        console.log('🔊 Playing "hello-world"');
        
        // Wait 2 seconds then hang up
        setTimeout(async () => {
          await ari.channels.hangup({ channelId: channel.id });
          console.log('📴 Call ended\n');
        }, 2000);
        
      } catch (err) {
        console.error('❌ Error:', err.message);
      }
    });
    
    // Start the application
    ari.start('my-ari-app');
    console.log('🚀 ARI app "my-ari-app" is ready!');
    console.log('📞 Call extension 300 to test\n');
    console.log('Waiting for calls... (Ctrl+C to exit)');
  })
  .catch(err => {
    console.error('❌ Failed to connect:', err.message);
    console.log('\nTroubleshooting:');
    console.log('1. Check if Asterisk is running: docker ps | grep asterisk');
    console.log('2. Check ARI: curl -u admin:asterisk123 http://localhost:8089/ari/applications');
  });

// Keep process running
process.on('SIGINT', () => {
  console.log('\n👋 Shutting down...');
  process.exit();
});
