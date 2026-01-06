import { useState } from "react";
import RepoList from "../../components/repo-list/repo-list";
import DepartmentList from "../../components/department-list/DepartmentList";
import SelectedRepoDep from "../../components/selected-repo-dep/selected-repo-dep";

interface RepoItem {
  id: string;
  title: string;
  repoName?: string;
}

const Dashboard = () => {
  const [firstSelected, setFirstSelected] = useState<RepoItem | null>(null);
  const [selectedDepartments, setSelectedDepartments] = useState<string[]>([]);
  const [selectedUsers, setSelectedUsers] = useState<string[]>([]);

  return (
    <div>

      <ol className="flex items-center w-full px-4 lg:px-8">
        <li className="flex-1 flex items-center text-fg-brand after:content-[''] after:flex-1 after:h-1 after:border-b after:border-brand-subtle after:border-4 after:ms-4 after:rounded-full">
          <span className="flex items-center justify-center w-10 h-10 bg-brand-softer rounded-full lg:h-12 lg:w-12 shrink-0">
            1
          </span>
        </li>
<li className="flex-1 flex items-center text-fg-brand after:content-[''] after:flex-1 after:h-1 after:border-b after:border-brand-subtle after:border-4 after:ms-4 after:rounded-full">
          <span className="flex items-center justify-center w-10 h-10 bg-brand-softer rounded-full lg:h-12 lg:w-12 shrink-0">
            2
          </span>
        </li>
        <li className=" flex items-center justify-end">
          <span
            className={`flex items-center justify-center w-10 h-10 ${
              firstSelected ? "bg-brand-softer" : "bg-neutral-tertiary"
            } rounded-full lg:h-4 lg:w-18 shrink-0`}
          >
            3
          </span>
        </li>
      </ol>

      <div className="w-full mt-6">
        <div className="grid grid-cols-3 gap-4 w-full">

          <div>
            <RepoList onSelect={(item) => setFirstSelected(item)} />
          </div>

          <div>
            <DepartmentList
              disabled={!firstSelected}
              onSelectionChange={(sel) => {
                setSelectedDepartments(sel.departments);
                setSelectedUsers(sel.users);
              }}
            />
          </div>

          <div>
            <SelectedRepoDep repo={firstSelected} departments={selectedDepartments} users={selectedUsers} />
          </div>

        </div>
      </div>
    </div>
  );
};

export default Dashboard;