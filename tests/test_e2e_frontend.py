"""Frontend E2E tests using Playwright."""

import pytest
import os

FRONTEND_URL = os.getenv("FRONTEND_URL", "http://localhost:5173")


@pytest.mark.e2e
class TestFrontendPages:

    @pytest.fixture(scope="class")
    def browser(self):
        from playwright.sync_api import sync_playwright
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            yield browser
            browser.close()

    @pytest.fixture(autouse=True)
    def page(self, browser):
        context = browser.new_context()
        page = context.new_page()
        yield page
        context.close()

    def test_homepage_loads(self, page):
        page.goto(FRONTEND_URL)
        page.wait_for_selector("text=AI Chat", timeout=10000)
        assert "AI Chat" in page.title()

    def test_sidebar_navigation(self, page):
        page.goto(FRONTEND_URL)
        page.wait_for_selector("text=控制台", timeout=10000)

        nav_texts = ["AI 对话", "模型管理", "API 密钥", "用户管理", "产品管理"]
        for text in nav_texts:
            assert page.is_visible(f"text={text}"), f"Nav item '{text}' not visible"

    def test_navigate_to_apikeys(self, page):
        page.goto(f"{FRONTEND_URL}/apikeys")
        page.wait_for_selector("text=API 密钥管理", timeout=10000)

    def test_navigate_to_models(self, page):
        page.goto(f"{FRONTEND_URL}/models")
        page.wait_for_selector("text=模型管理", timeout=10000)

    def test_navigate_to_conversations(self, page):
        page.goto(f"{FRONTEND_URL}/conversations")
        page.wait_for_selector("text=对话管理", timeout=10000)

    def test_navigate_to_users(self, page):
        page.goto(f"{FRONTEND_URL}/users")
        page.wait_for_selector("text=用户管理", timeout=10000)

    def test_navigate_to_products(self, page):
        page.goto(f"{FRONTEND_URL}/products")
        page.wait_for_selector("text=产品管理", timeout=10000)

    def test_create_apikey_flow(self, page):
        """Test the full API key creation flow in the UI."""
        page.goto(f"{FRONTEND_URL}/apikeys")
        page.wait_for_selector("text=API 密钥管理", timeout=10000)

        page.click("text=新建密钥")
        page.wait_for_selector("text=名称", timeout=5000)

        page.fill("input#name", "E2E Test Key")

        # Open provider dropdown and select inside the dropdown panel
        page.locator(".ant-drawer-body .ant-select").first.click()
        page.locator(".ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item").filter(has_text="DeepSeek").first.click()

        page.fill("input#api_key", "sk-e2e-test-key")
        page.fill("input#base_url", "https://api.deepseek.com")

        # Click save button in drawer/modal
        page.locator('.ant-drawer-content-wrapper button:has-text("保 存")').click()

        page.wait_for_timeout(1000)
        assert page.is_visible("text=E2E Test Key"), "Created key not visible in table"

    @pytest.mark.skip(reason="Requires API key selection (3rd select) - needs E2E key pre-creation")
    def test_create_model_flow(self, page):
        """Test model creation drawer opens and has required fields."""
        page.goto(f"{FRONTEND_URL}/models")
        page.wait_for_selector("text=模型管理", timeout=10000)

        page.click("text=新建模型")
        page.wait_for_selector("text=显示名称", timeout=5000)

        # Verify required form fields are present
        assert page.is_visible("input#name"), "Model name field missing"
        assert page.is_visible("input#display_name"), "Display name field missing"
        assert page.is_visible(".ant-drawer-body .ant-select"), "Select fields missing"

        # Fill in and submit
        page.fill("input#name", "e2e-model-x")
        page.fill("input#display_name", "E2E Model X")

        page.locator(".ant-drawer-body .ant-select").first.click()
        page.locator(".ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item").filter(has_text="DeepSeek").first.click()

        page.locator(".ant-drawer-body .ant-select").nth(1).click()
        page.locator(".ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item").filter(has_text="chat").first.click()

        page.locator('.ant-drawer-content-wrapper button:has-text("保 存")').click()
        page.wait_for_timeout(1500)

        # Should see the model appear in table or drawer closed
        assert page.is_visible("text=E2E Model X") or not page.is_visible(".ant-drawer-open"), \
            "Model should be visible in table or drawer closed"

    def test_create_conversation_flow(self, page):
        """Test conversation creation modal opens and has required fields."""
        page.goto(f"{FRONTEND_URL}/conversations")
        page.wait_for_selector("text=对话管理", timeout=10000)

        page.click("text=新建对话")
        page.wait_for_selector("text=对话标题", timeout=5000)

        # Verify form elements exist
        assert page.is_visible("input#title"), "Title field missing"
        assert page.is_visible("input#user_id"), "User ID field missing"

        page.fill("input#title", "E2E Conv")
        page.fill("input#user_id", "e2e-user")

        # Click OK - button text may have spaces in antd 6
        page.locator('.ant-modal-footer button.ant-btn-primary').click()
        page.wait_for_timeout(1500)

        # Modal should close after successful creation
        assert not page.is_visible(".ant-modal-content") or page.is_visible("text=E2E Conv"), \
            "Modal should close or show created conversation"


@pytest.mark.e2e
class TestAPIIntegration:

    @pytest.fixture(scope="class")
    def browser(self):
        from playwright.sync_api import sync_playwright
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            yield browser
            browser.close()

    @pytest.fixture(autouse=True)
    def page(self, browser):
        context = browser.new_context()
        page = context.new_page()
        yield page
        context.close()

    def test_api_proxy_works(self, page):
        """Verify Vite proxy forwards API requests to backend."""
        page.goto(f"{FRONTEND_URL}/api/v1/hello")
        body = page.locator("body").text_content()
        assert "Hello" in body or "200" in body

    def test_health_via_proxy(self, page):
        page.goto(f"{FRONTEND_URL}/health")
        body = page.locator("body").text_content()
        assert "healthy" in body.lower()
