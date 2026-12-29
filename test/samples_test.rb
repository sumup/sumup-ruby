# frozen_string_literal: true

require_relative "test_helper"

class SamplesTest < Minitest::Test
  ROOT = File.expand_path("..", __dir__)
  SPEC = JSON.parse(File.read(File.join(ROOT, "openapi.json")))
  CATALOG = JSON.parse(File.read(File.join(ROOT, "code-samples.json")))

  def test_catalog_uses_the_shared_sdk_sample_format
    assert_equal 1, CATALOG.fetch("schemaVersion")
    assert_equal "ruby", CATALOG.fetch("language")
    assert_equal({"module" => "sumup", "version" => SumUp::VERSION}, CATALOG.fetch("sdk"))
    expected = SPEC.fetch("paths").values.flat_map { |item| item.values.filter_map { |operation| operation["operationId"] if operation.is_a?(Hash) } }
    expected.concat(SPEC.fetch("webhooks").values.map { |item| item.fetch("post").fetch("operationId") })
    assert_equal expected.sort, CATALOG.fetch("samples").map { |sample| sample.fetch("operationId") }.uniq.sort
    assert_operator CATALOG.fetch("samples").size, :>, expected.size
  end

  CATALOG.fetch("samples").each do |sample|
    define_method("test_#{sample.fetch("id").gsub(/\W/, "_")}") do
      if sample.key?("eventType")
        check_event_sample(sample)
        next
      end

      operation = SPEC.fetch("paths").fetch(sample.fetch("path")).fetch(sample.fetch("httpMethod").downcase)
      status = operation.fetch("responses").keys.find { |code| code.start_with?("2") }.to_i
      @test_client = build_client(json_response({}, status: status))
      code = sample.fetch("sample").sub('SumUp::Client.new(api_key: ENV.fetch("SUMUP_API_KEY"))', "TEST_CLIENT")
      namespace = Module.new
      namespace.const_set(:TEST_CLIENT, @test_client)
      namespace.module_eval(code, sample.fetch("id"), 1)
      request = @transport.requests.fetch(0)
      assert_equal sample.fetch("httpMethod"), request.method
      template = Regexp.escape(sample.fetch("path")).gsub(/\\\{[^}]+\\\}/, "[^/]+")
      assert_match(/\A#{template}\z/, request.uri.path)
      assert_equal 1, @transport.requests.size
      assert_equal "Bearer test-key", request.headers.fetch("authorization")
    end
  end

  private

  def check_event_sample(sample)
    event_type = sample.fetch("eventType")
    operation = SPEC.fetch("webhooks").fetch(event_type).fetch("post")
    assert_equal operation.fetch("operationId"), sample.fetch("operationId")
    payload = operation.dig("requestBody", "content", "application/json", "examples").values.first.fetch("value")
    body = JSON.generate(payload)
    secret = "test-signing-secret"
    timestamp = Time.now.to_i
    digest = OpenSSL::HMAC.hexdigest("SHA256", secret, "v1:#{timestamp}:#{body}")

    receiver = Module.new
    receiver.const_set(:TEST_CLIENT, build_client)
    code = sample.fetch("sample")
      .sub('SumUp::Client.new(api_key: ENV.fetch("SUMUP_API_KEY"))', "TEST_CLIENT")
      .sub('ENV.fetch("SUMUP_EVENT_SECRET")', secret.inspect)
    handler = receiver.module_eval(code, sample.fetch("id"), 1)
    assert_output("#{payload.fetch("id")}\n") { handler.handle(body, signature: "t=#{timestamp},v1=#{digest}") }
    assert_empty @transport.requests
  end
end
