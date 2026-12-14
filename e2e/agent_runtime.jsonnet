// Agent runtime definition used by the end-to-end test against AWS Emulator.
// It also exercises the native functions that call STS and ECR.
local identity = std.native('callerIdentity')();
local message = std.native('env')('E2E_MESSAGE', 'hello');

{
  agentRuntimeName: 'acrun_e2e',
  roleArn: 'arn:aws:iam::' + identity.account + ':role/acrun-e2e-runtime',
  agentRuntimeArtifact: {
    containerConfiguration: {
      containerUri: std.native('ecrImageUri')('acrun-e2e/agent', 'latest'),
    },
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
