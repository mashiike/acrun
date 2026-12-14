// Agent runtime definition used by the end-to-end test against AWS Emulator.
// It also exercises the callerIdentity native function, which calls STS.
// ecrImageUri is not used: AWS Emulator's ECR returns a localhost repository
// URI, which AgentCore rejects.
local identity = std.native('callerIdentity')();
local message = std.native('env')('E2E_MESSAGE', 'hello');

{
  agentRuntimeName: 'acrun_e2e',
  roleArn: 'arn:aws:iam::' + identity.account + ':role/acrun-e2e-runtime',
  agentRuntimeArtifact: {
    containerConfiguration: {
      containerUri: identity.account + '.dkr.ecr.us-east-1.amazonaws.com/acrun-e2e/agent:latest',
    },
  },
  // The service applies these defaults when the field is left out, and diff
  // would then report them.
  lifecycleConfiguration: {
    idleRuntimeSessionTimeout: 900,
    maxLifetime: 28800,
  },
  networkConfiguration: {
    networkMode: 'PUBLIC',
  },
  protocolConfiguration: {
    serverProtocol: 'HTTP',
  },
  environmentVariables: {
    MESSAGE: message,
  },
  tags: {
    env: 'e2e',
    message: message,
  },
}
